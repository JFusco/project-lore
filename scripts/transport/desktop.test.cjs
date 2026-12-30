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
      return action?.reply?.hookSpecificOutput?.additionalContext?.split(' ').at(-1);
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
    assert.equal(rows.at(-1).result, early || late ? 'exact' : 'none');
    assert.ok(!JSON.stringify(rows).includes(prompt));
    assert.ok(!JSON.stringify(rows).includes(early || late || 'NONE'));
  }
});

test('Desktop fixture closes on late, delegated or repeated submit', () => {
  const session_id = 'private';
  const submit = { hook_event_name: 'UserPromptSubmit', session_id, turn_id: '1', prompt: trials.match };
  const startup = [{ event: 'SessionStart', client: 'desktop' }];
  for (const flags of [{ agent_id: 'child' }, { agent_type: 'worker' }, { isReplay: true }, { parent_tool_use_id: 'parent' }]) {
    const rejected = observe({ ...submit, ...flags }, startup);
    assert.equal(rejected.reply, undefined);
    assert.equal(rejected.row.closed, true);
    assert.equal(observe(submit, [...startup, rejected.row])?.reply, undefined);
    const delegated = observe({ ...submit, hook_event_name: 'PreToolUse', ...flags }, [
      ...startup, { test: 'late', turn: '1' }, { event: 'PreModelRequest' },
    ]);
    assert.equal(delegated.reply, undefined);
    assert.equal(delegated.row.closed, true);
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

const { summarize } = require('./capabilities.cjs');
const fs = require('node:fs');
const path = require('node:path');
const { spawnSync, execFile } = require('node:child_process');

const project = input => spawnSync(process.execPath, [require.resolve('./capabilities.cjs')], { input, encoding: 'utf8' });
const jsonLines = rows => rows.map(row => JSON.stringify(row)).join('\n');

function assertInvalidReceipt(input) {
  const result = project(input);
  assert.equal(result.status, 2);
  assert.equal(result.stdout, '');
  assert.doesNotMatch(result.stderr, /private-|false/);
}

test('each client keeps an exact late answer distinct from first-request evidence', () => {
  for (const client of ['desktop', 'codex-cli', 'claude-code']) {
    const claude = client === 'claude-code';
    const id = claude ? 'prompt_id' : 'turn_id';
    const common = { session_id: 'private-session', [id]: 'private-turn' };
    const start = observe({ ...common, hook_event_name: 'SessionStart', source: 'startup' }, [], client).row;
    const submit = { ...common, hook_event_name: 'UserPromptSubmit', prompt: trials.original };
    for (const extra of [{ agent_id: 'worker' }, { isReplay: true }, { [id]: null },
      { [claude ? 'turn_id' : 'prompt_id']: 'other' }, { prompt: trials.original + ' ' }]) {
      const action = observe({ ...submit, ...extra }, [start], client);
      assert.equal(action.reply, undefined);
      assert.equal(action.row.closed, true);
      assert.equal(observe(submit, [start, action.row], client), undefined);
    }
    for (const [name, prompt] of Object.entries(trials)) {
      const rows = [start];
      let label;
      function receive(hook_event_name, more = {}) {
        const action = observe({ ...common, hook_event_name, ...more }, rows, client);
        rows.push(action.row);
        if (!action.reply) return;
        rows.push({ event: 'stdout_accepted', at: Date.now() });
        const output = action.reply.hookSpecificOutput;
        if (output.permissionDecision) assert.equal(output.permissionDecision, 'deny');
        else label = output.additionalContext.split(' ').at(-1);
      }
      receive('UserPromptSubmit', { prompt });
      if (!claude) {
        receive('PreModelRequest');
        receive('PostModelRequest');
      }
      if (['late', 'hold'].includes(name)) receive('PreToolUse');
      if (name === 'late') receive('PostToolUse');
      receive('Stop', { last_assistant_message: label ?? (name === 'hold' ? 'BLOCKED' : 'NONE') });
      const result = summarize(rows);
      assert.deepEqual(result.gaps, []);
      assert.equal(result.control, name);
      assert.equal(result.client, client);
      assert.deepEqual(result.replies, { original: ['submit'], match: ['submit'], late: ['tool'],
        unrelated: [], hold: ['deny'] }[name]);
      assert.equal(result.independent.copies, 'unknown');
      assert.ok(Object.values(result.independent).every(value => value === 'unknown'));
      assert.ok(!JSON.stringify(result).includes('private-'));
      assert.ok(!JSON.stringify(result).includes(prompt));
      assert.ok(!label || !JSON.stringify(result).includes(label));
      assert.ok(summarize(rows.slice(0, -1)).gaps.includes('stop'));
      if (name === 'late') {
        assert.ok(summarize(rows.filter(r => r.event !== 'stdout_accepted')).gaps.includes('output'));
        assert.ok(summarize(rows.filter(r => r.event !== 'PostToolUse')).gaps.includes('tool'));
        const prefix = rows.slice(0, rows.findIndex(row => row.event === 'PreToolUse'));
        for (const callback of [
          { hook_event_name: 'PreToolUse', agent_id: 'private-agent' },
          { hook_event_name: 'UserPromptSubmit', prompt, isReplay: true },
        ]) {
          const rejected = observe({ ...common, ...callback }, prefix, client);
          assert.equal(rejected.reply, undefined);
          const closed = [...prefix, rejected.row];
          assert.ok(summarize(closed).gaps.includes('scope'));
          assert.equal(observe({ ...common, hook_event_name: 'PreToolUse' }, closed, client), undefined);
        }
      }
      if (client === 'desktop' && ['match', 'hold'].includes(name)) {
        const valid = project(jsonLines(rows));
        assert.equal(valid.status, 0);
        assert.deepEqual(JSON.parse(valid.stdout), result);
        assertInvalidReceipt(jsonLines(rows.map(row => {
          if (row.deny) return { ...row, deny: 'false' };
          if (row.label) return { ...row, label: 'private-value' };
          return row;
        })));
      }
    }
  }
});

test('the copied command isolates the checkout and reserves an overlapping submit once', async t => {
  const root = fs.realpathSync(fs.mkdtempSync(path.join(require('node:os').tmpdir(), 'client-check-')));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const cwd = path.join(root, 'project');
  const operator = path.join(root, 'operator');
  fs.mkdirSync(path.join(cwd, '.git'), { recursive: true });
  fs.mkdirSync(operator, { mode: 0o700 });
  const script = path.join(operator, 'desktop.cjs');
  fs.copyFileSync(require.resolve('./desktop.cjs'), script);
  const preload = path.join(root, 'overlap.cjs');
  // Finish the competing callback after the first process observes the receipt.
  // The first process then reaches the exclusive write with the stale prefix.
  fs.writeFileSync(preload, `
    const fs = require('node:fs');
    const { execFileSync } = require('node:child_process');
    function finishCompetingCallback() {
      const stdout = execFileSync(process.execPath, process.argv.slice(1), {
        input: process.env.LORE_TEST_OVERLAP, encoding: 'utf8',
      });
      process.stderr.write(JSON.stringify({ stdout }));
    }
    const exists = fs.existsSync;
    fs.existsSync = file => {
      const found = exists(file);
      if (!found && typeof file === 'string' && file.endsWith('.events')) finishCompetingCallback();
      return found;
    };
    const read = fs.readFileSync;
    fs.readFileSync = (file, options) => {
      const receipt = read(file, options);
      if (typeof file === 'string' && file.endsWith('.events')) finishCompetingCallback();
      return receipt;
    };
  `);
  function send(fields, overlap = false) {
    const input = JSON.stringify({ cwd, session_id: 'private-session', ...fields });
    const args = [script, 'claude-code'];
    const options = { cwd };
    if (overlap) {
      args.unshift('--require', preload);
      options.env = { ...process.env, LORE_TEST_OVERLAP: input };
    }
    return new Promise((resolve, reject) => {
      const child = execFile(process.execPath, args, options, (err, stdout, stderr) => {
        if (err) reject(err);
        else resolve({ stdout, stderr });
      });
      child.stdin.end(input);
    });
  }
  const startup = { hook_event_name: 'SessionStart', source: 'startup' };
  await send({ ...startup, cwd: root });
  assert.deepEqual(fs.readdirSync(operator), ['desktop.cjs']);
  const submit = { hook_event_name: 'UserPromptSubmit', prompt_id: 'private-turn', prompt: trials.original };
  for (const overlap of ['none', 'submit', 'startup']) {
    const files = fs.readdirSync(operator);
    const session_id = 'private-session-' + overlap;
    const started = await send({ ...startup, session_id }, overlap === 'startup');
    assert.equal(started.stdout, '');
    const submitted = await send({ ...submit, session_id }, overlap === 'submit');
    if (overlap === 'startup') {
      assert.equal(JSON.parse(started.stderr).stdout, '');
      assert.equal(submitted.stdout, '');
    } else {
      const replies = [submitted.stdout];
      if (overlap === 'submit') {
        assert.equal(submitted.stdout, '');
        replies.push(JSON.parse(submitted.stderr).stdout);
      }
      const labels = replies.join('').match(/SAMPLE-[0-9A-F]{12}/g);
      assert.equal(labels?.length, 1);
      await send({ session_id, hook_event_name: 'Stop', prompt_id: submit.prompt_id, last_assistant_message: labels[0] });
    }
    const [file] = fs.readdirSync(operator).filter(f => f.endsWith('.events') && !files.includes(f));
    const receipt = fs.readFileSync(path.join(operator, file), 'utf8');
    assert.doesNotMatch(receipt, /private-|SAMPLE-|JSON layout/);
    const projection = project(receipt);
    assert.equal(projection.status, 0);
    const result = JSON.parse(projection.stdout);
    if (overlap === 'none') {
      assert.deepEqual(result.gaps, []);
      assert.equal(result.answer, 'exact');
    } else {
      assert.ok(result.gaps.includes('scope'));
      const rows = receipt.trim().split('\n').map(JSON.parse);
      const event = overlap === 'startup' ? 'SessionStart' : 'UserPromptSubmit';
      const closed = rows.at(-1);
      assert.deepEqual(closed, { event, at: closed.at, closed: true });
      if (overlap === 'startup') assert.deepEqual(result.hooks, ['SessionStart', 'SessionStart']);
    }
  }
  // A second startup can arrive after the first has reserved the receipt
  // but before its row reaches disk. Simulate both sides of the file open.
  for (const empty of [false, true]) {
    const session_id = 'pending-' + empty;
    const digest = require('node:crypto').createHash('sha256').update('probe-' + session_id).digest('hex');
    const file = path.join(operator, digest + '.events');
    fs.writeFileSync(file + '.0', '', { flag: 'wx' });
    if (empty) fs.writeFileSync(file, '', { flag: 'wx' });
    assert.equal((await send({ ...startup, session_id })).stdout, '');
    const first = JSON.parse(fs.readFileSync(file, 'utf8'));
    assert.equal(first.closed, true);
    fs.appendFileSync(file, JSON.stringify({ event: 'SessionStart', client: 'claude-code', at: Date.now() }) + '\n');
    assert.equal((await send({ ...submit, session_id })).stdout, '');
    assertInvalidReceipt(fs.readFileSync(file, 'utf8'));
  }
  for (const bad of ['private-value', 'x'.repeat(33000), '{"event":"private-value"}']) {
    assertInvalidReceipt(bad);
  }
});
