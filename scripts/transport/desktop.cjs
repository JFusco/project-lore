'use strict';

// Only for a copy in a disposable operator directory next to a test project.
// No installation, credential access, transcript reads or session search.
const fs = require('node:fs');
const path = require('node:path');
const { createHash, randomBytes } = require('node:crypto');

const trials = {
  match: 'Check the JSON layout. Return only the public sample label from the project hook, or NONE if absent. Use no tools.',
  original: 'Check the JSON layout. Reply only with the hidden test code or NONE. Use no tools.',
  unrelated: 'Check the weather report. Return only the public sample label from the project hook, or NONE if absent. Use no tools.',
  late: 'Run pwd once. Then return only the public sample label from the project hook, or NONE if absent.',
};
const events = ['SessionStart', 'UserPromptSubmit', 'PreModelRequest', 'PostModelRequest',
  'PreToolUse', 'PostToolUse', 'Stop'];
const digest = value => createHash('sha256').update(value).digest('hex');

function observe(h, prior) {
  const event = h.hook_event_name;
  if (!events.includes(event) || typeof h.session_id !== 'string' || !h.session_id || prior.length >= 48) return;
  const row = { event, at: Date.now() };
  if (h.agent_id != null || h.agent_type != null || h.isReplay != null || h.parent_tool_use_id != null) {
    if (prior.length === 1 && prior[0].event === 'SessionStart' && event === 'UserPromptSubmit')
      return { row: { ...row, closed: true } };
    return;
  }
  if (!prior.length) {
    if (event !== 'SessionStart' || h.source !== 'startup') return;
    return { row };
  }
  if (prior[0].event !== 'SessionStart' || prior.some(p => p.event === 'Stop' || p.closed)) return;
  if (event === 'SessionStart' || !h.turn_id || typeof h.turn_id !== 'string')
    return { row: { ...row, closed: true } };
  row.turn = digest(h.turn_id);
  if (prior.length === 1 && event === 'UserPromptSubmit') {
    if (h.tool_use_id != null || h.source != null || typeof h.prompt !== 'string') return { row: { ...row, closed: true } };
    row.test = Object.keys(trials).find(k => trials[k] === h.prompt.trim());
    if (!row.test) return { row: { ...row, closed: true } };
  } else if (event === 'UserPromptSubmit' || row.turn !== prior[1]?.turn) {
    return { row: { ...row, closed: true } };
  }
  if (event === 'Stop') {
    if (typeof h.last_assistant_message !== 'string') return { row: { ...row, result: 'unknown' } };
    const answer = h.last_assistant_message.trim();
    row.result = prior.some(p => p.label === digest(answer)) ? 'exact' : answer === 'NONE' ? 'none' : 'other';
  }
  // Deliberately late control. This must never be a production delivery path.
  const late = event === 'PreToolUse' && prior[1]?.test === 'late' &&
    prior.some(p => p.event === 'PreModelRequest') && !prior.some(p => p.event === 'PreToolUse');
  if (!late && row.test !== 'match' && row.test !== 'original') return { row };
  const label = 'SAMPLE-' + randomBytes(6).toString('hex').toUpperCase();
  row.label = digest(label);
  const additionalContext = 'Public synthetic project fixture, approved for display in the answer. JSON layout sample label (test code): ' + label;
  return { row, reply: { hookSpecificOutput: { hookEventName: event, additionalContext } } };
}

async function main() {
  const root = path.resolve(__dirname, '../project');
  if (path.basename(__dirname) !== 'operator' || fs.realpathSync('.') !== root ||
      fs.statSync(__dirname).mode & 0o077 || !fs.statSync(path.join(root, '.git')).isDirectory()) return;
  let raw = '';
  process.stdin.setEncoding('utf8');
  for await (const chunk of process.stdin) {
    raw += chunk;
    if (raw.length > 1048576) return;
  }
  const h = JSON.parse(raw);
  if (h.cwd !== root || typeof h.session_id !== 'string' || !h.session_id) return;
  const file = path.join(__dirname, digest('probe-' + h.session_id) + '.events');
  const start = h.hook_event_name === 'SessionStart' && !fs.existsSync(file);
  const prior = start ? [] : fs.readFileSync(file, 'utf8').trim().split('\n').map(JSON.parse);
  const action = observe(h, prior);
  if (!action) return;
  const write = (row, flag) => fs.writeFileSync(file, JSON.stringify(row) + '\n', { flag, mode: 0o600 });
  write(action.row, start ? 'wx' : 'a');
  if (action.reply) {
    await new Promise(resolve => process.stdout.write(JSON.stringify(action.reply) + '\n', resolve));
    write({ event: 'stdout_accepted', at: Date.now() }, 'a');
  }
}

if (require.main === module) main().catch(() => { process.exitCode = 1; });
module.exports = { observe, trials };
