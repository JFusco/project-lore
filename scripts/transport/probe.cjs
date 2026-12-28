'use strict';

const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const { randomBytes } = require('node:crypto');
const { setTimeout: delay } = require('node:timers/promises');
const { inspect, matches } = require('./evidence.cjs');
const { profile } = require('./profile.cjs');
const { reply } = require('./provider.cjs');

const token = () => randomBytes(16).toString('hex');

function rehearsalContext(mode, { lesson, withheld }) {
  if (mode === 'withheld') {
    if (lesson !== '' || typeof withheld !== 'string' || !withheld) throw Error();
    return { marker: withheld, reply: '' };
  }
  if (typeof lesson !== 'string' || !lesson || withheld !== undefined) throw Error();
  const marker = token() + ' ' + lesson;
  return { marker, reply: marker };
}

async function probe(client, mode, signal, trial) {
  const claude = client === 'claude';
  let marker = trial ? undefined : token();
  const prompt = trial?.prompt ?? token(),
    secret = '/' + token();
  const calls = [1, 2].map(() => ({ id: 'call_' + token(), tag: token(), proof: token() }));
  const started = new Date().toISOString();
  const t0 = performance.now(),
    events = [];
  const log = (kind, data = {}) => events.push({ kind, ms: Math.round(performance.now() - t0), ...data });
  let session,
    delayedHookResponse,
    requests = 0,
    sent = 0,
    active = false,
    compacting = false;
  async function hook(res, h) {
    if (h.kind === 'SessionStart' && !session) session = h.session;
    const same = Boolean(session && session === h.session);
    if (h.kind === 'PreCompact') compacting = true;
    if (h.kind === 'PostCompact') compacting = false;
    if (h.kind === 'unavailable') log('unavailable');
    if (h.kind === 'UserPromptSubmit' && h.prompt === prompt) {
      log('submit', { same });
      if (mode === 'timeout') {
        delayedHookResponse = res;
        await delay(2000);
        if (res.destroyed) return;
      }
      if (trial) {
        if (!same || events.filter((e) => e.kind === 'submit').length !== 1) throw Error();
        const context = rehearsalContext(mode, await trial.lookup(prompt));
        marker = context.marker;
        return res.end(context.reply);
      }
      return res.end(mode === 'late' ? '' : marker);
    }
    if (['SessionStart', 'PreCompact', 'PostCompact', 'Stop'].includes(h.kind)) {
      log(h.kind, { same, resume: h.source === 'resume' });
    }
    if (['PreToolUse', 'PostToolUse', 'start', 'finish'].includes(h.kind)) {
      const index = calls.findIndex((c) => c.tag === h.tag);
      if (h.kind === 'start' || h.kind === 'finish') {
        log(h.kind, { index, rpc: h.rpc });
      } else {
        log(h.kind, { index, matched: index >= 0 && calls[index].id === h.call, same });
      }
      if (h.kind === 'finish' && index >= 0) {
        if (trial?.format && index === 0) await trial.result(h.price);
        return res.end(calls[index].proof + (mode === 'late' && index === 0 ? ' ' + marker : ''));
      }
    }
    res.end();
  }

  async function receive(req, res) {
    // Observe the hook reply before reading the model request body.
    let hookReply;
    if (delayedHookResponse?.headersSent) hookReply = 'sent';
    else if (delayedHookResponse) hookReply = delayedHookResponse.destroyed ? 'disconnected' : 'withheld';
    let data = '';
    req.setEncoding('utf8');
    for await (const chunk of req) {
      data += chunk;
      if (data.length > 2 * 1024 * 1024) throw Error();
    }
    const route = req.url.split('?')[0];
    if (req.method !== 'POST') return res.writeHead(404).end();
    if (route === secret) return hook(res, JSON.parse(data));
    if (route !== secret + (claude ? '/v1/messages' : '/v1/responses')) return res.writeHead(404).end();
    const body = JSON.parse(data);
    requests++;
    if (active || compacting) {
      if (!marker) throw Error();
      const observed = inspect(body, claude, prompt, marker, calls);
      if (mode === 'missing' && requests === 1) {
        log('unacknowledged', { prompt: observed.prompt, results: observed.results });
      } else {
        log('request', { ...observed, hookReply });
      }
    }
    if (!active || compacting) {
      return reply(res, claude, requests, null, mode === 'compact' && requests === 1);
    }
    if (mode === 'failure')
      return res
        .writeHead(400, { 'Content-Type': 'application/json' })
        .end(JSON.stringify({ type: 'error', error: { type: 'invalid_request_error', message: 'fixture' } }));
    const call = mode === 'offline' ? undefined : calls[sent++];
    if (trial?.format && call && sent === 1) call.format = true;
    reply(res, claude, requests, call);
  }

  const server = http.createServer({ requestTimeout: 5000, headersTimeout: 5000 }, (req, res) => {
    receive(req, res).catch(() => {
      log('invalid');
      res.writeHead(400).end();
    });
  });
  server.maxConnections = 16;
  const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'lore-probe-')));
  try {
    await new Promise((resolve, reject) => server.once('error', reject).listen(0, '127.0.0.1', resolve));
    const { launch, version } = profile(
      root,
      client,
      'http://127.0.0.1:' + server.address().port + secret,
      mode,
      signal,
      trial?.checkout,
    );
    if (mode === 'resume' || mode === 'compact') {
      if ((await launch(token())) !== 0 || !/^[0-9a-f-]{36}$/.test(session)) throw Error();
      if (claude && mode === 'compact' && (await launch('/compact', session)) !== 0) throw Error();
      log('restart');
    }
    active = true;
    const exit = await launch(prompt, session);
    const children = events.filter((e) => e.kind === 'start').map((e) => e.rpc);
    const row = {
      client,
      version,
      mode,
      started,
      exit,
      events: events.map(({ rpc, ...e }) => (rpc == null ? e : { ...e, child: children.indexOf(rpc) })),
    };
    return trial ? row : { ...row, control: matches(row) ? 'observed' : 'unknown' };
  } finally {
    server.close();
    server.closeAllConnections();
    fs.rmSync(root, { force: true, recursive: true, maxRetries: 5 });
  }
}

async function main(args) {
  const [client] = args;
  if (args.length !== 1 || !['codex', 'claude', 'bundled'].includes(client) || process.platform === 'win32') {
    console.error('Usage on macOS or Linux: node scripts/transport/probe.cjs codex|claude|bundled');
    process.exitCode = 2;
    return;
  }
  const controller = new AbortController();
  for (const name of ['SIGINT', 'SIGTERM']) process.on(name, () => controller.abort());
  for (const mode of ['first', 'late', 'timeout', 'failure', 'resume', 'compact', 'offline']) {
    const row = await probe(client, mode, controller.signal);
    console.log(JSON.stringify({ evidence: 'loopback', live: 'unknown', ...row }));
    if (row.control !== 'observed' || controller.signal.aborted) process.exitCode = 1;
    if (controller.signal.aborted) return;
  }
}

module.exports = { probe, rehearsalContext };

if (require.main === module) main(process.argv.slice(2)).catch(() => {
  console.error('Fixture could not complete. Check client availability and disposable profile cleanup.');
  process.exitCode = 1;
});
