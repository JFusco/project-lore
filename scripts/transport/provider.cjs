'use strict';

// Fixed local responses. The only action offered is our disposable stdio tool.
function reply(res, claude, serial, call, fill = false) {
  res.writeHead(200, { 'Content-Type': 'text/event-stream' });
  function send(type, data = {}) {
    res.write('event: ' + type + '\ndata: ' + JSON.stringify({ type, ...data }) + '\n\n');
  }
  const id = 'msg_' + serial;
  if (claude) {
    send('message_start', {
      message: {
        id,
        type: 'message',
        role: 'assistant',
        content: [],
        model: 'claude-sonnet-4-6',
        stop_reason: null,
        usage: { input_tokens: 5, output_tokens: 1 },
      },
    });
    const block = call
      ? { type: 'tool_use', id: call.id, name: 'mcp__fixture__wait', input: {} }
      : { type: 'text', text: '' };
    send('content_block_start', { index: 0, content_block: block });
    const delta = call
      ? { type: 'input_json_delta', partial_json: JSON.stringify({ tag: call.tag }) }
      : { type: 'text_delta', text: 'done' };
    send('content_block_delta', { index: 0, delta });
    send('content_block_stop', { index: 0 });
    send('message_delta', {
      delta: { stop_reason: call ? 'tool_use' : 'end_turn', stop_sequence: null },
      usage: { output_tokens: 1 },
    });
    send('message_stop');
  } else {
    const response = { id: 'resp_' + serial, object: 'response', status: 'in_progress', output: [] };
    send('response.created', { response });
    const item = call
      ? {
          id: 'fc_' + serial,
          type: 'function_call',
          call_id: call.id,
          namespace: 'mcp__fixture',
          name: call.format ? 'format' : 'wait',
          arguments: JSON.stringify({ tag: call.tag }),
        }
      : { id, type: 'message', role: 'assistant', content: [{ type: 'output_text', text: 'done' }] };
    send('response.output_item.added', {
      item: call ? { ...item, arguments: '' } : { ...item, content: [] },
      output_index: 0,
    });
    if (call) {
      send('response.function_call_arguments.delta', {
        item_id: item.id,
        delta: item.arguments,
        output_index: 0,
      });
    } else {
      send('response.output_text.delta', { item_id: id, delta: 'done', output_index: 0, content_index: 0 });
    }
    send('response.output_item.done', { item, output_index: 0 });
    send('response.completed', {
      response: {
        ...response,
        ...(fill ? { usage: { input_tokens: 18000, output_tokens: 1, total_tokens: 18001 } } : {}),
        output: [item],
        status: 'completed',
      },
    });
  }
  res.end();
}

module.exports = { reply };
