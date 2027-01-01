#!/usr/bin/env node
// Disposable process double. Talk only to the exercise's local listener.
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');

async function main() {
  const args = process.argv.slice(2);
  assert.equal(args[0], 'exec');
  for (const flag of ['--ephemeral', '--strict-config', '--json', '--no-read-memories', '--no-subagents']) {
    assert.ok(args.includes(flag));
  }
  assert.ok(!args.includes('--sandbox'));
  assert.equal(args[args.indexOf('--web-search') + 1], 'disabled');
  const { CODEX_HOME, HOME, OPENAI_API_KEY } = process.env;
  assert.equal(OPENAI_API_KEY, undefined);
  assert.equal(CODEX_HOME, path.join(HOME, '.codex'));
  const config = fs.readFileSync(path.join(CODEX_HOME, 'config.toml'), 'utf8');
  assert.match(config, /default_permissions="lore"/);
  assert.doesNotMatch(config, /sandbox_mode|workspace-write/);
  assert.match(config, /"work\/sample.json"="write"/);
  assert.match(config, /shell_tool=false/);
  const url = config.match(/base_url="([^"]+)"/)[1] + '/responses';
  const { hooks } = JSON.parse(fs.readFileSync(path.join(CODEX_HOME, 'hooks.json')));
  async function post(target, payload) {
    assert.match(target, /^http:\/\/127\.0\.0\.1:\d+\/[0-9a-f]{48}(?:\/v1\/responses)?$/);
    const r = await fetch(target, {method: 'POST', redirect: 'error', body: JSON.stringify(payload)});
    assert.equal(r.status, 200);
    return r;
  }
  const cwd = process.cwd();
  const file = path.join(cwd, 'work', 'sample.json');
  const original = fs.readFileSync(file, 'utf8');
  assert.equal(fs.readFileSync('sample.json', 'utf8'), original);
  const n = JSON.parse(original)[0];
  const mode = n === 3 ? path.basename(path.dirname(process.argv[1])) : '';
  const session_id = 'synthetic-' + n;
  const turn_id = 'first';
  async function hook(name, data) {
    const command = hooks[name][0].hooks[0].command;
    if (name === 'PreToolUse') assert.ok(command.endsWith(' || exit 2'));
    const target = command.split(' || ')[0].split(' ').at(-1);
    return (await post(target, {session_id, cwd, hook_event_name: name, ...data})).json();
  }
  const emit = (type, data) => console.log(JSON.stringify({type, ...data}));
  emit('thread.started', {thread_id: mode === 'swapped' ? 'other' : session_id});
  await hook('SessionStart', {source: 'startup'});
  const prompt = args.at(-1);
  const answer = await hook('UserPromptSubmit', {prompt, turn_id});
  const message = (role, text) => ({type:'message', role, content:[{type:'input_text', text}]});
  const input = [];
  if (n === 3) {
    assert.equal(prompt, 'Check the JSON layout.');
    const block = answer.hookSpecificOutput.additionalContext;
    assert.equal(JSON.parse(block).guidance.length, 1);
    input.push(message('developer', block));
    if (mode === 'duplicate') input.push(message('developer', block));
  } else {
    assert.deepEqual(answer, {});
  }
  input.push(message('user', prompt));
  const tools = [{type: 'custom', name: 'apply_patch'}];
  emit('turn.started');
  const client_metadata = {session_id, thread_id: session_id, turn_id};
  const request = {input, tools, client_metadata};
  if (mode === 'warmup') request.generate = false;
  if (mode === 'wrong-turn') request.client_metadata = {...client_metadata, turn_id: 'other'};
  if (mode === 'continued') request.previous_response_id = 'previous';
  const text = await (await post(url, request)).text();
  const events = text.split('\n').filter(l=>l.startsWith('data: ')).map(l=>JSON.parse(l.slice(6)));
  const patch = events.find(e => e.type === 'response.output_item.done').item;
  const formatted = JSON.stringify([n], null, 2) + '\n';
  assert.equal(patch.name, 'apply_patch');
  assert.equal(patch.input, ['*** Begin Patch','*** Update File: '+file,'@@','-'+original,
    '+[','+  '+n,'+]','*** End Patch'].join('\n'));
  const permission = {turn_id, tool_use_id: patch.call_id, tool_target_is_remote: false,
    tool_name: patch.name, tool_input:{command: patch.input}};
  const allow = await hook('PreToolUse', permission);
  assert.equal(allow.hookSpecificOutput.permissionDecision, 'allow');
  const change = {id:'item', type:'file_change', changes:[{path:file, kind:'update'}]};
  emit('item.started', {item:{...change, status:'in_progress'}});
  fs.writeFileSync(file, mode === 'changed' ? '[\n  4\n]\n' : formatted);
  emit('item.completed', {item:{...change, status:'completed'}});
  const output = 'Exit code: 0\nWall time: 0.1 seconds\nOutput:\nSuccess. Updated the following files:\nM '+file+'\n';
  if (mode !== 'missing-post') await hook('PostToolUse', {...permission, tool_response:output});
  const result = {id:'out', type:'custom_tool_call_output', call_id:patch.call_id, output};
  input.push(patch, result);
  if (mode === 'replay') input.push(result);
  if (mode === 'swapped-return') client_metadata.thread_id = 'other';
  assert.ok((await (await post(url, {input, tools, client_metadata})).text()).includes('response.completed'));
  emit('item.completed', {item:{id:'message', type:'agent_message', text:'done'}});
  await hook('Stop', {turn_id, stop_hook_active:false, last_assistant_message:'done'});
  emit('turn.completed', {usage:{}});
}
main().catch(()=>{process.exitCode=1});
