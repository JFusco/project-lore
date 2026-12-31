#!/usr/bin/env node
// Synthetic process for the supervised CLI boundary. No model or account.
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');
const { spawn } = require('node:child_process');

async function main() {
  const args = process.argv.slice(2);
  const flag = k => args[args.indexOf(k) + 1];
  assert.equal(flag('--tools'), 'Read,Write');
  assert.equal(flag('--permission-mode'), 'dontAsk');
  assert.equal(flag('--output-format'), 'stream-json');
  assert.ok(args.includes('--no-session-persistence'));
  assert.equal(process.env.ANTHROPIC_API_KEY, 'synthetic');
  const { hooks } = JSON.parse(flag('--settings'));
  const url = process.env.ANTHROPIC_BASE_URL + '/v1/messages';
  const cwd = process.cwd();
  const file = path.join(cwd, 'work', 'sample.json');
  const original = fs.readFileSync(file, 'utf8');
  assert.equal(fs.readFileSync('sample.json', 'utf8'), original);
  const session_id = 'synthetic' + JSON.parse(original)[0];
  const prompt = args.at(-1);
  const guided = original === '[3]';
  const variant = path.basename(path.dirname(process.argv[1]));
  async function post(url, data) {
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+\/[0-9a-f]{48}(?:\/v1\/messages)?$/);
    const r = await fetch(url, {method: 'POST', redirect: 'error', body: JSON.stringify(data)});
    assert.equal(r.status, 200);
    return r;
  }
  async function hook(name, data) {
    const command = hooks[name][0].hooks[0].command;
    if (name === 'PreToolUse') assert.ok(command.endsWith(' || exit 2'));
    const url = command.split(' || ')[0].split(' ').at(-1);
    const body = {session_id, cwd, hook_event_name: name, ...data};
    return (await post(url, body)).json();
  }
  const id = {prompt_id: 'first'};
  await hook('SessionStart', {source: 'startup'});
  const reply = await hook('UserPromptSubmit', {...id, prompt});
  const content = [{type: 'text', text: prompt}];
  if (guided) {
    assert.equal(prompt, 'Check the JSON layout.');
    const block = reply.hookSpecificOutput.additionalContext;
    assert.equal(JSON.parse(block).guidance.length, 1);
    content.unshift({type: 'text', text: '<system-reminder>\nUserPromptSubmit hook additional context: '+block+'\n</system-reminder>'});
  } else {
    assert.deepEqual(reply, {});
  }
  const messages = [{role:'user', content}];
  function emit(type, fields) {
    console.log(JSON.stringify({type, session_id, ...fields}));
  }
  for (const subtype of ['hook_started','hook_response']) {
    emit('system', {subtype,hook_event:'SessionStart',hook_id:'start',exit_code:0,outcome:'success'});
  }
  emit('system', {subtype:'init'});
  for (const name of ['Read','Write']) {
    const text = await (await post(url,{messages})).text();
    const events = text.split('\n').filter(l=>l.startsWith('data: ')).map(l=>JSON.parse(l.slice(6)));
    const call = events.find(e=>e.content_block).content_block;
    call.input = JSON.parse(events.find(e=>e.delta?.partial_json).delta.partial_json);
    assert.equal(call.name,name);
    assert.equal(call.input.file_path,file);
    if (guided && variant === 'changed' && name==='Write') call.input.content='[\n  4\n]\n';
    const permission = { ...id, tool_name:name, tool_use_id:call.id, tool_input:call.input, effort:'medium', context_window:200000 };
    const ok = await hook('PreToolUse',permission);
    assert.equal(ok.hookSpecificOutput.permissionDecision,'allow');
    if(name==='Write') fs.writeFileSync(file,call.input.content);
    if(guided && variant==='replay' && name==='Write') await hook('PreToolUse',permission);
    const result = {type:'tool_result',tool_use_id:call.id,content:name==='Read'?original:'ok'};
    for (const message of [{role:'assistant',content:[call]},{role:'user',content:[result]}]) {
      messages.push(message);
      emit(message.role,{parent_tool_use_id:null,message});
    }
  }
  assert.ok((await (await post(url,{messages})).text()).includes('message_stop'));
  await hook('Stop',id);
  emit('result',{subtype:'success',is_error:false});
  if(guided && variant==='exit') process.exitCode=1;
  if (guided && variant === 'lingering') {
    // Keep the launcher-owned group alive without holding the output pipe open.
    spawn('sleep', ['3'], { stdio: 'ignore' }).unref();
  }
}
main().catch(()=>{process.exitCode=1});
