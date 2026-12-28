'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const path = require('node:path');
const { inspect, matches, rehearsalReceipt } = require('./evidence.cjs');
const { rehearsalContext } = require('./probe.cjs');

function sample(mode = 'first') {
  const context = ['late', 'timeout', 'withheld'].includes(mode) ? 0 : 1;
  const request = (ms, results, markers = context) => ({
    kind: 'request',
    ms,
    prompt: true,
    context,
    markers,
    results,
    firstResultMarked: mode === 'late' && results[0] === 1,
  });
  const events = [
    { kind: 'SessionStart', same: true, ms: 0 },
    { kind: 'submit', same: true, ms: 5 },
    request(1000, [0, 0]),
  ];
  if (mode === 'timeout') events[2].hookReply = 'withheld';
  for (const index of [0, 1]) {
    const ms = 1010 + 400 * index;
    const hook = { index, matched: true, same: true };
    events.push(
      { kind: 'PreToolUse', ...hook, ms },
      { kind: 'start', index, child: index, ms: ms + 1 },
      { kind: 'finish', index, child: index, ms: ms + 351 },
      { kind: 'PostToolUse', ...hook, ms: ms + 355 },
      request(ms + 360, [1, index], ['timeout', 'withheld'].includes(mode) ? 0 : 1),
    );
  }
  events.push({ kind: 'Stop', ms: 1800, same: true });
  return { mode, exit: 0, events };
}

test('only the first eligible request can establish timely delivery', () => {
  for (const mode of ['first', 'late', 'timeout', 'withheld']) assert(matches(sample(mode)));
  assert(!matches({ ...sample('late'), mode: 'first' }));
  assert(!matches({ ...sample('timeout'), mode: 'late' }));
  for (const patch of [{ markers: 2 }, { prompt: false }, { context: 0 }]) {
    const row = sample();
    Object.assign(row.events[2], patch);
    assert(!matches(row));
  }
  const row = sample();
  row.events.splice(2, 0, { ...row.events[2], markers: 0 });
  assert(!matches(row));
  assert(!matches({ ...sample(), events: sample().events.slice(0, 2) }));
});

test('replay, mismatched parent or child, short delay and missing results fail closed', () => {
  for (const [i, patch] of [
    [3, { matched: false }],
    [4, { index: 1 }],
    [5, { ms: 1012 }],
    [6, { same: false }],
    [7, { results: [0, 1] }],
    [9, { child: 0 }],
    [10, { child: 0 }],
    [11, { index: 0 }],
    [12, { results: [1, 0] }],
  ]) {
    const row = sample();
    Object.assign(row.events[i], patch);
    assert(!matches(row));
  }
  const row = sample();
  row.events.splice(4, 0, row.events[4]);
  assert(!matches(row));
});

test('withheld and unrelated prompts detect the actual withheld advice', () => {
  const advice = 'When formatting a price, always show two digits after the decimal point, including a leading zero for single-digit cents.';
  const calls = [{ id: 'call-1', proof: 'first proof' }, { id: 'call-2', proof: 'second proof' }];
  for (const prompt of ['Format a price.', 'Count the headings.']) {
    const row = sample('withheld');
    const { marker, reply } = rehearsalContext(row.mode, { lesson: '', withheld: advice });
    assert.equal(reply, '');
    for (const text of [prompt, prompt + ' Lesson 1 v1. ' + advice]) {
      const body = { input: [{ role: 'user', content: text }] };
      Object.assign(row.events[2], inspect(body, false, prompt, marker, calls));
      assert.equal(matches(row), text === prompt);
      assert.equal(rehearsalReceipt(row)?.delivery, text === prompt ? 'absent' : undefined);
    }
  }
  assert.throws(() => rehearsalContext('withheld', { lesson: '' }));
});

test('missing acknowledgment keeps delivery unknown and requires the same prompt and action', () => {
  const row = sample('missing');
  const first = row.events[2];
  assert.equal(rehearsalReceipt(row), undefined);
  row.events[2] = { kind: 'unacknowledged', ms: first.ms, prompt: first.prompt, results: first.results };
  assert(matches(row));
  assert.equal(rehearsalReceipt(row).delivery, 'unknown');
  assert.equal(rehearsalReceipt({ ...row, mode: 'first' }), undefined);
  for (const [i, patch] of [
    [2, { prompt: false }],
    [2, { results: undefined }],
    [2, { results: [1, 0] }],
    [2, { context: 1 }],
    [3, { matched: false }],
    [3, { same: false }],
  ]) {
    const events = row.events.slice();
    events[i] = { ...events[i], ...patch };
    assert(!matches({ ...row, events }));
    assert.equal(rehearsalReceipt({ ...row, events }), undefined);
  }
});

test('negative controls require their own observations', () => {
  const { events } = sample();
  const failed = { mode: 'failure', exit: 1, events: events.slice(0, 3) };
  assert(matches(failed));
  assert(!matches({ ...failed, exit: null }));
  assert(!matches({ ...failed, events: [...failed.events, events.at(-1)] }));
  const offline = { mode: 'offline', exit: 0, events: [...failed.events, events.at(-1)] };
  assert(!matches(offline));
  offline.events.unshift({ kind: 'unavailable', ms: 0 });
  assert(matches(offline));
  const resumed = sample('resume');
  assert(!matches(resumed));
  resumed.events.splice(
    1,
    0,
    { kind: 'restart', ms: 1 },
    { kind: 'SessionStart', same: true, resume: true, ms: 2 },
  );
  assert(matches(resumed));
  resumed.mode = 'compact';
  assert(!matches(resumed));
  const background = { ...events[2], ms: 3, prompt: false, markers: 0, context: 0 };
  resumed.events.splice(3, 0, { kind: 'PreCompact', same: true, ms: 3 }, background, {
    kind: 'PostCompact',
    same: true,
    ms: 4,
  });
  assert(matches(resumed));
  background.markers = 1;
  assert(!matches(resumed));
});

test('timeout requires the hook reply to be unavailable at the first request', () => {
  const row = sample('timeout');
  const first = row.events[2];
  assert(matches(row));
  first.ms = 600;
  assert(!matches(row));
  first.ms = 1000;

  // A disconnected hook is still without a reply after the two-second delay.
  for (const event of row.events.slice(2)) event.ms += 1500;
  first.hookReply = 'disconnected';
  assert(matches(row));
  first.hookReply = 'sent';
  assert(!matches(row));
  delete first.hookReply;
  assert(!matches(row));
});

for (const claude of [true, false]) {
  const format = claude ? 'Messages' : 'Responses';
  const prompt = 'fixture prompt';
  const marker = 'fixture marker';
  const calls = [
    { id: 'call-1', proof: 'first proof' },
    { id: 'call-2', proof: 'second proof' },
  ];

  const result = (id, text) =>
    claude
      ? { type: 'tool_result', tool_use_id: id, content: text }
      : { type: 'function_call_output', call_id: id, output: text };
  const request = (text, ...outputs) => {
    const user = { role: 'user', content: [{ type: 'text', text }] };
    if (claude) user.content.push(...outputs);
    const body = claude ? { messages: [user] } : { input: [user, ...outputs] };
    return inspect(body, claude, prompt, marker, calls);
  };

  test(format + ' late marker must accompany the first call proof', () => {
    const row = sample('late');
    const [first, second] = calls;
    const marked = result(first.id, first.proof + ' ' + marker);
    Object.assign(row.events[2], request(prompt));
    Object.assign(row.events[7], request(prompt, marked));
    Object.assign(row.events[12], request(prompt, marked, result(second.id, second.proof)));
    assert(matches(row));

    Object.assign(row.events[7], request(prompt, result(first.id, first.proof), result('unrelated', marker)));
    assert(!matches(row));
  });

  test(format + ' rejects multiple results for one call within a request', () => {
    const row = sample();
    const text = prompt + ' ' + marker;
    const [first, second] = calls;
    const correct = result(first.id, first.proof);
    Object.assign(row.events[2], request(text));
    Object.assign(row.events[7], request(text, correct));
    Object.assign(row.events[12], request(text, correct, result(second.id, second.proof)));
    assert(matches(row));

    for (const extra of [result(first.id, 'wrong proof'), correct, { ...correct, is_error: true }]) {
      Object.assign(row.events[7], request(text, correct, extra));
      assert(!matches(row));
    }
  });
}

test('metadata cannot prove context and only a bound result echoes the child proof', () => {
  for (const claude of [true, false]) {
    const user = { role: 'user', content: [{ type: 'text', text: 'fixture prompt' }] };
    const result = claude
      ? { type: 'tool_result', tool_use_id: 'native', content: 'proof' }
      : { type: 'function_call_output', call_id: 'native', output: 'proof' };
    const body = { tools: ['secret marker'], input: [user, result], messages: [user] };
    if (claude) user.content.push(result);
    const read = () =>
      inspect(body, claude, 'fixture prompt', 'secret marker', [{ id: 'native', proof: 'proof' }]);
    assert.deepEqual(read(), { prompt: true, context: 0, markers: 0, results: [1], firstResultMarked: false });
    result[claude ? 'tool_use_id' : 'call_id'] = 'different';
    user.content[0].text += ' secret marker';
    assert.deepEqual(read(), { prompt: true, context: 1, markers: 1, results: [0], firstResultMarked: false });
  }
});

test('invalid client cannot launch a probe or reflect caller data', () => {
  const p = spawnSync(process.execPath, [path.join(__dirname, 'probe.cjs'), 'PRIVATE_CANARY'], {
    encoding: 'utf8',
  });
  assert.equal(p.status, 2);
  assert.equal(p.stdout, '');
  assert(!p.stderr.includes('PRIVATE_CANARY'));
});
