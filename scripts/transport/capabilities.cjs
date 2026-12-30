'use strict';

// One explicitly selected disposable receipt. Never open a profile or look
// up a session. Even valid callback rows cannot certify an outbound request.
const { clients, events, trials } = require('./desktop.cjs');

function summarize(rows) {
  if (!Array.isArray(rows) || rows.length < 1 || rows.length > 49) throw Error();
  const [start, submit] = rows;
  if (start.event !== 'SessionStart' || !clients.includes(start.client)) throw Error();
  const count = event => rows.filter(r => r.event === event).length;
  const index = event => rows.findIndex(r => r.event === event);
  const known = submit?.event === 'UserPromptSubmit' && typeof submit.test === 'string' &&
    Object.hasOwn(trials, submit.test);
  const gaps = new Set();
  if (!known || count('UserPromptSubmit') !== 1) gaps.add('submit');
  if (count('SessionStart') !== 1 || rows.some(r => r.closed)) gaps.add('scope');
  const stop = rows.at(-1);
  if (stop.event !== 'Stop' || count('Stop') !== 1) gaps.add('stop');
  const model = index('PreModelRequest');
  const before = count('PreToolUse');
  const after = count('PostToolUse');
  const tool = index('PreToolUse');
  const claude = start.client === 'claude-code';
  if (!claude && (model < 2 || (tool >= 0 && model > tool))) gaps.add('request-order');
  if (!claude && count('PreModelRequest') !== count('PostModelRequest')) gaps.add('request-pair');
  if (known) {
    const late = submit.test === 'late';
    if (before !== Number(late || submit.test === 'hold') || after !== Number(late) ||
        (late && index('PostToolUse') <= tool)) gaps.add('tool');
  }
  const replies = [];
  let requests = 0;
  for (const [i, row] of rows.entries()) {
    if (!Number.isSafeInteger(row.at) || row.at < 0 ||
        (!events.includes(row.event) && row.event !== 'stdout_accepted') ||
        (Object.hasOwn(row, 'deny') && row.deny !== true) ||
        (Object.hasOwn(row, 'label') && (typeof row.label !== 'string' || !/^[0-9a-f]{64}$/.test(row.label)))) throw Error();
    if (i && row.at < rows[i - 1].at) gaps.add('clock');
    if (row.event === 'PreModelRequest') requests++;
    if (row.event === 'PostModelRequest') requests--;
    if (requests < 0 || requests > 1 || (claude && requests)) gaps.add('request-pair');
    if (row.event === 'stdout_accepted') {
      if (!rows[i - 1]?.label && !rows[i - 1]?.deny) gaps.add('output');
      continue;
    }
    if (i && (!/^[0-9a-f]{64}$/.test(row.turn) || row.turn !== submit.turn)) gaps.add('scope');
    if (row.label || row.deny) {
      if ((row.deny && (row.label || row.event !== 'PreToolUse')) ||
          (row.label && !['PreToolUse', 'UserPromptSubmit'].includes(row.event))) gaps.add('reply');
      replies.push(row.deny ? 'deny' : row.event === 'UserPromptSubmit' ? 'submit' : 'tool');
      if (rows[i + 1]?.event !== 'stdout_accepted') gaps.add('output');
    }
  }
  const expected = known ? { match: 'submit', original: 'submit', unrelated: '', late: 'tool', hold: 'deny' }[submit.test] : '';
  if (replies.join(',') !== expected) gaps.add('reply');
  const answer = stop.event === 'Stop' && ['exact', 'none', 'blocked', 'other'].includes(stop.result) ? stop.result : 'unknown';
  const wanted = submit?.test === 'hold' ? 'blocked' : submit?.test === 'unrelated' ? 'none' : 'exact';
  if (!known || answer !== wanted) gaps.add('answer');
  return {
    client: start.client,
    control: known ? submit.test : 'unknown',
    hooks: rows.map(r => r.event),
    replies,
    answer,
    gaps: [...gaps],
    // A caller can supply IDs and text. Refuse to promote them into proof.
    independent: {
      humanStart: 'unknown', originalInput: 'unknown', session: 'unknown', turn: 'unknown',
      checkout: 'unknown', firstRequest: 'unknown', copies: 'unknown', toolHeld: 'unknown',
      receiverEdit: 'unknown', writerSettled: 'unknown',
    },
  };
}

async function main() {
  if (process.argv.length !== 2) throw Error();
  let raw = '';
  process.stdin.setEncoding('utf8');
  for await (const part of process.stdin) {
    raw += part;
    if (raw.length > 32768) throw Error();
  }
  console.log(JSON.stringify(summarize(raw.trim().split('\n').map(JSON.parse))));
}

if (require.main === module) main().catch(() => {
  console.error('Invalid fixture receipt. Evidence unknown.');
  process.exitCode = 2;
});
module.exports = { summarize };
