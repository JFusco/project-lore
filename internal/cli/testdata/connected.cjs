#!/usr/bin/env node
// Synthetic child for the CLI boundary test. No installed client or model.
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');

async function main() {
  const args = process.argv.slice(2);
  const { HOME, CODEX_HOME, CLAUDE_CONFIG_DIR, OPENAI_API_KEY, ANTHROPIC_API_KEY } = process.env;
  const codex = Boolean(CODEX_HOME);
  assert.equal(OPENAI_API_KEY, undefined);
  assert.equal(ANTHROPIC_API_KEY, codex ? undefined : 'synthetic');
  assert.equal(path.dirname(CODEX_HOME || CLAUDE_CONFIG_DIR), HOME);
  assert.equal(path.dirname(process.cwd()), path.dirname(HOME));
  assert.equal(fs.readFileSync('sample.json', 'utf8'), '[3]');
  const config = codex
    ? fs.readFileSync(path.join(CODEX_HOME, 'hooks.json'), 'utf8')
    : args[args.indexOf('--settings') + 1];
  const { hooks } = JSON.parse(config);
  const provider = codex
    ? fs.readFileSync(path.join(CODEX_HOME, 'config.toml'), 'utf8').match(/base_url="([^"]+)"/)[1] + '/responses'
    : process.env.ANTHROPIC_BASE_URL + '/v1/messages';
  const prompt = args.at(-1);
  const match = prompt === 'Check the JSON layout.';
  assert.ok(match || prompt === 'Check the weather.');
  const turn = codex ? { turn_id: 'turn' } : { prompt_id: 'turn' };
  async function post(url, body) {
    assert.match(url, /^http:\/\/127\.0\.0\.1:\d+\/[0-9a-f]{48}(?:\/v1\/(messages|responses))?$/);
    const response = await fetch(url, { method: 'POST', redirect: 'error', body: JSON.stringify(body) });
    assert.equal(response.status, 200);
    return response;
  }
  async function send(name, fields) {
    const url = hooks[name][0].hooks[0].command.split(' ').at(-1);
    return (await post(url, {
      session_id: 'sample', hook_event_name: name, cwd: process.cwd(), ...fields,
    })).json();
  }
  await send('SessionStart', { source: 'startup' });
  const reply = await send('UserPromptSubmit', { ...turn, prompt });
  const content = [{ type: codex ? 'input_text' : 'text', text: prompt }];
  const messages = [{ role: 'user', content }];
  if (match) {
    const block = reply.hookSpecificOutput.additionalContext;
    assert.equal(JSON.parse(block).guidance.length, 1);
    if (codex) {
      messages.push({ type: 'message', role: 'developer', content: [{ type: 'input_text', text: block }] });
    } else {
      content.unshift({ type: 'text', text: '<system-reminder>\nUserPromptSubmit hook additional context: ' + block + '\n</system-reminder>' });
    }
  } else {
    assert.deepEqual(reply, {});
  }
  // Both installed clients add metadata using the user role before the prompt.
  if (codex) {
    const text = '<environment_context>\n  <cwd>' + process.cwd() + '</cwd>\n</environment_context>';
    messages.unshift({ type: 'message', role: 'user', content: [{ type: 'input_text', text }] });
  } else {
    content.unshift(...['# Environment\nLocal exercise', 'You are powered by a local sample.',
      '<total_tokens>12345678 tokens left</total_tokens>', "Today's date is 2026-12-31."].map(value => ({
      type: 'text', text: '<system-reminder>\n' + value + '\n</system-reminder>',
    })));
  }
  const request = codex
    ? {input: messages, client_metadata: {session_id: 'sample', thread_id: 'sample', ...turn}}
    : {messages};
  const result = await post(provider, request);
  assert.ok((await result.text()).includes(codex ? 'response.completed' : 'message_stop'));
  await send('Stop', turn);
  process.stdout.write('DEMO_SECRET');
  process.stderr.write('DEMO_SECRET');
}

main().catch(() => { process.exitCode = 1; });
