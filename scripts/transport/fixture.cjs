'use strict';

// Copied into the empty test home. Only the local witness knows the marker.
const { createInterface } = require('node:readline');
const { setTimeout: delay } = require('node:timers/promises');

async function main(mode, url) {
  if (!/^http:\/\/127\.0\.0\.1:\d+\/[a-f0-9]{32}$/.test(url)) throw Error();
  async function notify(event) {
    const response = await fetch(url, {
      method: 'POST',
      body: JSON.stringify(event),
      redirect: 'error',
      signal: AbortSignal.timeout(4000),
    });
    if (!response.ok) throw Error();
    return response.text();
  }
  if (mode === 'hook') {
    let input = '';
    for await (const chunk of process.stdin) {
      input += chunk;
      if (input.length > 1024 * 1024) throw Error();
    }
    const h = JSON.parse(input);
    const text = await notify({
      kind: h.hook_event_name,
      session: h.session_id,
      source: h.source,
      call: h.tool_use_id,
      tag: h.tool_input?.tag,
      prompt: h.prompt,
    });
    if (text)
      console.log(
        JSON.stringify({
          hookSpecificOutput: { hookEventName: h.hook_event_name, additionalContext: text },
        }),
      );
    return;
  }

  if (mode === 'offline') {
    await notify({ kind: 'unavailable' });
    return;
  }
  if (!['mcp', 'price'].includes(mode)) throw Error();
  for await (const line of createInterface({ input: process.stdin })) {
    const { method, id, params } = JSON.parse(line);
    if (id == null) continue;
    let result = {};
    if (method === 'initialize') {
      result = {
        protocolVersion: params.protocolVersion,
        capabilities: { tools: {} },
        serverInfo: { name: 'fixture', version: '1' },
      };
    } else if (method === 'tools/list') {
      result = {
        tools: [
          {
            name: 'wait',
            annotations: { readOnlyHint: true, openWorldHint: false },
            description: 'Delay one fixture result',
            inputSchema: {
              type: 'object',
              properties: { tag: { type: 'string' } },
              required: ['tag'],
              additionalProperties: false,
            },
          },
        ],
      };
      if (mode === 'price')
        result.tools.push({ ...result.tools[0], name: 'format', description: 'Format a fixture price' });
    } else if (
      method === 'tools/call' &&
      (params.name === 'wait' || (mode === 'price' && params.name === 'format'))
    ) {
      const child = { rpc: id, tag: params.arguments.tag };
      await notify({ kind: 'start', ...child });
      await delay(350);
      const price = params.name === 'format' ? (905 / 100).toFixed(2) : undefined;
      const text = await notify({ kind: 'finish', ...child, price });
      result = { content: [{ type: 'text', text }] };
    }
    console.log(JSON.stringify({ jsonrpc: '2.0', id, result }));
  }
}

main(...process.argv.slice(2)).catch(() => {
  process.exitCode = 1;
});
