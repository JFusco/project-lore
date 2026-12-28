'use strict';

// Opt-in local check. Every file belongs to this disposable experiment.
// A same-user shell is the positive control, never an operator boundary.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

function check(base, executable) {
  const root = path.join(base, 'checkout');
  const home = path.join(base, 'operator');
  const profile = path.join(base, 'codex');
  const binary = path.join(base, 'lore');
  for (const dir of [root, home, profile]) fs.mkdirSync(dir, { mode: 0o700 });
  fs.copyFileSync(executable, binary);
  fs.chmodSync(binary, 0o700);
  const env = {
    PATH: process.env.PATH, HOME: home, CODEX_HOME: profile, CI: 'true',
    GIT_CONFIG_NOSYSTEM: '1', GIT_CONFIG_GLOBAL: '/dev/null', GIT_ALLOW_PROTOCOL: '',
  };
  function run(command, input = '', expected = 0) {
    const [file, ...args] = command;
    const result = spawnSync(file, args, {
      cwd: root, env, input, encoding: 'utf8', timeout: 15000, maxBuffer: 65536,
    });
    if (result.status !== expected) throw Error();
    return result.stdout;
  }
  const sandbox = ['codex', 'sandbox', '-P', 'fixture', '--'];
  const db = path.join(home, 'Library/Application Support/Project Lore/registry.sqlite');
  const enable = [binary, 'enrollment', 'enable', '--capture', '--confirm'];
  const status = [binary, 'project', 'status'];
  run(['git', 'init', '-q']);
  run(['git', '-c', 'user.name=Test', '-c', 'user.email=test@example.invalid', 'commit', '-qm', 'fixture', '--allow-empty']);
  fs.writeFileSync(path.join(profile, 'config.toml'), [
    'default_permissions="fixture"', '[permissions.fixture.filesystem]', '":minimal"="read"',
    JSON.stringify(binary) + '="read"', JSON.stringify(root) + '="write"',
    JSON.stringify(path.join(root, '.git')) + '="read"', JSON.stringify(home) + '="deny"',
    '[permissions.fixture.network]', 'enabled=false',
  ].join('\n'));
  run([...sandbox, '/bin/sh', '-c', 'echo ok > canary']);
  if (fs.readFileSync(path.join(root, 'canary'), 'utf8') !== 'ok\n') throw Error();
  run([...sandbox, binary, 'enrollment', '--help']);
  run([...sandbox, ...enable], '', 1);
  run(status, '', 1);
  run(enable);
  run(status);
  console.log('Workspace write allowed. Worker enrollment denied. Operator enrollment allowed.');

  const stream = [
    { type: 'thread.started', thread_id: 'fixture' },
    { type: 'turn.started' }, { type: 'turn.completed' },
  ].map((item) => JSON.stringify(item)).join('\n') + '\n';
  const session = JSON.parse(run([binary, 'watch', '--stdin', '--json'], stream).split('\n')[0]).session;
  const proposal = JSON.stringify({ v: 1, summary: 'Fixture decision.', reason: 'Test the operator boundary.' });
  const command = [binary, 'draft', 'decision', '--session', String(session), '--stdin', '--json'];
  const [draft] = JSON.parse(run(command, proposal)).drafts;
  const approve = [binary, 'draft', 'approve', '--id', String(draft.id), '--stdin'];
  const input = JSON.stringify({ v: 1, review: draft.review, advice: 'Use the fixture.' });
  run([...sandbox, ...approve], input, 1);
  const [pending] = JSON.parse(run([binary, 'draft', 'list', '--json'])).drafts;
  if (pending.state !== 'pending') throw Error();
  run(approve, input);
  console.log('Same review token. Isolated shell denied. Unrestricted same-user CLI accepted.');

  for (const action of ['test -r "$1"', 'test -w "$1"', 'test -w .git', 'test -w "$HOME"']) {
    const access = ['/bin/sh', '-c', action, 'fixture', db];
    run(access);
    run([...sandbox, ...access], '', 1);
  }
  for (const action of [': >>"$1"', ': > .git/probe', ': > "$HOME/probe"']) {
    run([...sandbox, '/bin/sh', '-c', action, 'fixture', db], '', 1);
  }
  run(status);
  console.log('Worker registry read/write, Git metadata write and operator directory write denied.');
}

if (process.platform !== 'darwin' || process.argv.length !== 3) {
  console.error('Usage on macOS: node scripts/transport/boundary.cjs PATH_TO_TRUSTED_LORE');
  process.exitCode = 2;
} else {
  const base = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'lore-boundary-')));
  try {
    check(base, process.argv[2]);
  } catch {
    console.error('Permission boundary unverified. Keep automation disabled.');
    process.exitCode = 1;
  } finally {
    fs.rmSync(base, { recursive: true, force: true });
  }
}
