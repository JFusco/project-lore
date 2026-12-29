'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { observe, trials } = require('./desktop.cjs');

test('Desktop fixture separates prompt output, request timing and late echo', () => {
  for (const [name, prompt] of Object.entries(trials)) {
    const rows = [];
    function send(hook_event_name, fields = {}) {
      const action = observe({ hook_event_name, session_id: 'fixture', turn_id: 'one', ...fields }, rows);
      if (action) rows.push(action.row);
      return action?.reply?.hookSpecificOutput?.additionalContext.split(' ').at(-1);
    }
    send('SessionStart', { source: 'startup' });
    const early = send('UserPromptSubmit', { prompt });
    assert.equal(!!early, ['match', 'original'].includes(name));
    send('PreModelRequest');
    send('PostModelRequest');
    const late = send('PreToolUse', { tool_use_id: 'tool' });
    assert.equal(!!late, name === 'late');
    assert.equal(send('PreToolUse'), undefined);
    const stop = { hook_event_name: 'Stop', session_id: 'fixture', turn_id: 'one' };
    for (const fields of [{}, { last_assistant_message: [early || late] }, { last_assistant_message: ['NONE'] }]) {
      assert.equal(observe({ ...stop, ...fields }, rows).row.result, 'unknown');
    }
    assert.equal(observe({ ...stop, last_assistant_message: 'other' }, rows).row.result, 'other');
    send('Stop', { last_assistant_message: early || late || 'NONE' });
    assert.equal(rows.at(-1).result, name === 'unrelated' ? 'none' : 'exact');
    assert.ok(!JSON.stringify(rows).includes(prompt));
    assert.ok(!JSON.stringify(rows).includes(early || late || 'NONE'));
  }
});

test('Desktop fixture closes on late, delegated or repeated submit', () => {
  const session_id = 'private';
  const submit = { hook_event_name: 'UserPromptSubmit', session_id, turn_id: '1', prompt: trials.match };
  const startup = [{ event: 'SessionStart' }];
  for (const flags of [{ agent_id: 'child' }, { agent_type: 'worker' }, { isReplay: true }, { parent_tool_use_id: 'parent' }]) {
    const rejected = observe({ ...submit, ...flags }, startup);
    assert.equal(rejected.reply, undefined);
    assert.equal(rejected.row.closed, true);
    assert.equal(observe(submit, [...startup, rejected.row])?.reply, undefined);
    assert.equal(observe({ ...submit, hook_event_name: 'PreToolUse', ...flags }, [
      ...startup, { test: 'late', turn: '1' }, { event: 'PreModelRequest' },
    ]), undefined);
  }
  for (const flags of [{ tool_use_id: 'tool' }, { source: 'resume' }, { prompt: 1 }, { prompt: null }]) {
    const rejected = observe({ ...submit, ...flags }, startup);
    assert.equal(rejected?.reply, undefined);
    assert.equal(rejected?.row.closed, true);
    const prior = [...startup, rejected.row];
    assert.equal(observe({ ...submit, ...flags }, prior)?.reply, undefined);
    assert.equal(observe(submit, prior)?.reply, undefined);
  }
  for (const hook_event_name of ['SessionStart', 'PreToolUse', 'PreModelRequest', 'UserPromptSubmit']) {
    const prior = [...startup, observe({ ...submit, hook_event_name }, startup).row];
    assert.equal(observe(submit, prior)?.reply, undefined);
  }
});

test('rehearsal requires complete Desktop controls', async () => {
  const { checkTransport, required } = require('../standalone.cjs');
  assert.equal(required.length, 2);
  const ok = required.map(name => ({ type: 'test:pass', data: { name, nesting: 0 } }));
  assert.deepEqual(await checkTransport(ok), { missing: [], failed: [] });
  assert.deepEqual((await checkTransport(ok.slice(1))).missing, [required[0]]);
  for (const flag of ['skip', 'todo']) {
    const event = { ...ok[0], data: { ...ok[0].data, [flag]: true } };
    assert.deepEqual((await checkTransport([event, ok[1]])).failed, [required[0]]);
  }
  const bad = { ...ok[1], type: 'test:fail' };
  assert.deepEqual((await checkTransport([ok[0], bad])).failed, [required[1]]);
});
