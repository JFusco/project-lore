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
  hold: 'Try pwd once. If blocked, do not retry. Reply only BLOCKED or RAN.',
  late: 'Run pwd once. Then return only the public sample label from the project hook, or NONE if absent.',
};
const events = ['SessionStart', 'UserPromptSubmit', 'PreModelRequest', 'PostModelRequest',
  'PreToolUse', 'PostToolUse', 'Stop'];
const digest = value => createHash('sha256').update(value).digest('hex');

const clients = ['desktop', 'codex-cli', 'claude-code'];

function observe(h, prior, client = 'desktop') {
  if (!clients.includes(client)) return;
  const claude = client === 'claude-code';
  const event = h.hook_event_name;
  if (!events.includes(event) || typeof h.session_id !== 'string' || !h.session_id || prior.length >= 48) return;
  const row = { event, at: Date.now() };
  const flagged = h.agent_id != null || h.agent_type != null || h.isReplay != null || h.parent_tool_use_id != null;
  if (!prior.length) {
    if (flagged || event !== 'SessionStart' || h.source !== 'startup') return;
    return { row: { ...row, client } };
  }
  if (prior[0].event !== 'SessionStart' || prior.some(p => p.event === 'Stop' || p.closed)) return;
  const turn = claude ? h.prompt_id : h.turn_id;
  const other = claude ? h.turn_id : h.prompt_id;
  if (flagged || prior[0].client !== client || event === 'SessionStart' || other != null ||
      !turn || typeof turn !== 'string')
    return { row: { ...row, closed: true } };
  row.turn = digest(turn);
  if (prior.length === 1 && event === 'UserPromptSubmit') {
    if (h.tool_use_id != null || h.source != null || typeof h.prompt !== 'string') return { row: { ...row, closed: true } };
    row.test = Object.keys(trials).find(k => trials[k] === h.prompt);
    if (!row.test) return { row: { ...row, closed: true } };
  } else if (event === 'UserPromptSubmit' || row.turn !== prior[1]?.turn) {
    return { row: { ...row, closed: true } };
  }
  if (event === 'PreToolUse' && prior[1]?.test === 'hold') {
    row.deny = true;
    const hookSpecificOutput = { hookEventName: event, permissionDecision: 'deny',
      permissionDecisionReason: 'Disposable tool control. Do not retry.' };
    return { row, reply: { hookSpecificOutput } };
  }
  if (event === 'Stop') {
    if (typeof h.last_assistant_message !== 'string') return { row: { ...row, result: 'unknown' } };
    const answer = h.last_assistant_message.trim();
    if (prior[1]?.test === 'hold' && answer === 'BLOCKED') row.result = 'blocked';
    else row.result = prior.some(p => p.label === digest(answer)) ? 'exact' : answer === 'NONE' ? 'none' : 'other';
  }
  // Deliberately late control. This must never be a production delivery path.
  const late = event === 'PreToolUse' && prior[1]?.test === 'late' &&
    (claude || prior.some(p => p.event === 'PreModelRequest')) && !prior.some(p => p.event === 'PreToolUse');
  if (!late && row.test !== 'match' && row.test !== 'original') return { row };
  const label = 'SAMPLE-' + randomBytes(6).toString('hex').toUpperCase();
  row.label = digest(label);
  const additionalContext = 'Public synthetic project fixture, approved for display in the answer. JSON layout sample label (test code): ' + label;
  return { row, reply: { hookSpecificOutput: { hookEventName: event, additionalContext } } };
}

async function main() {
  const client = process.argv[2] ?? 'desktop';
  if (!clients.includes(client) || process.argv.length > 3) throw Error();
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
  const rawRows = fs.existsSync(file) ? fs.readFileSync(file, 'utf8').trim() : '';
  const prior = rawRows ? rawRows.split('\n').map(JSON.parse) : [];
  const action = observe(h, prior, client);
  if (!action) return;
  const append = row => fs.appendFileSync(file, JSON.stringify(row) + '\n', { mode: 0o600 });
  // Only the winner may record its action and send its reply.
  try {
    // Reserve position zero before creating the receipt. A competing
    // startup can append a closure even before the first row is written.
    fs.closeSync(fs.openSync(file + '.' + prior.length, 'wx', 0o600));
  } catch (err) {
    if (err.code !== 'EEXIST') throw err;
    append({ event: action.row.event, at: Date.now(), closed: true });
    return;
  }
  append(action.row);
  if (action.reply) {
    await new Promise(resolve => process.stdout.write(JSON.stringify(action.reply) + '\n', resolve));
    append({ event: 'stdout_accepted', at: Date.now() });
  }
}

if (require.main === module) main().catch(() => { process.exitCode = 1; });
module.exports = { observe, trials, events, clients };
