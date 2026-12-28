'use strict';

const fs = require('node:fs');
const path = require('node:path');
const { spawn, spawnSync } = require('node:child_process');

function profile(root, client, url, mode, signal, checkout) {
  const claude = client === 'claude';
  const cwd = checkout ?? path.join(root, 'checkout');
  const home = path.join(root, 'home');
  const codex = path.join(home, '.codex');
  if (!checkout) fs.mkdirSync(cwd);
  fs.mkdirSync(codex, { recursive: true });
  const env = {
    PATH: process.env.PATH,
    GIT_ALLOW_PROTOCOL: '',
    HOME: home,
    CODEX_HOME: codex,
    TMPDIR: root,
    CLAUDE_CONFIG_DIR: path.join(home, '.claude'),
    ANTHROPIC_BASE_URL: url,
    ANTHROPIC_API_KEY: 'synthetic',
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: '1',
    DISABLE_AUTOUPDATER: '1',
    CI: 'true',
    TERM: 'dumb',
    NO_PROXY: '127.0.0.1',
  };
  const script = path.join(root, 'fixture.cjs');
  fs.copyFileSync(path.join(__dirname, 'fixture.cjs'), script);
  const quote = (s) => "'" + s.replaceAll("'", "'\\''") + "'";
  const command = [process.execPath, script, 'hook', url].map(quote).join(' ');
  const events = [
    'SessionStart',
    'UserPromptSubmit',
    'PreToolUse',
    'PostToolUse',
    'PreCompact',
    'PostCompact',
    'Stop',
  ];
  const hooks = {};
  for (const event of events) {
    hooks[event] = [{ hooks: [{ type: 'command', command, timeout: 1 }] }];
  }
  const args = [script, mode === 'offline' ? 'offline' : checkout ? 'price' : 'mcp', url];
  const fixture = { command: process.execPath, args };
  const persist = ['resume', 'compact'].includes(mode);
  if (!claude) {
    fs.writeFileSync(path.join(codex, 'hooks.json'), JSON.stringify({ hooks }));
    fs.writeFileSync(
      path.join(codex, 'config.toml'),
      [
        'model="gpt-5.4"',
        'model_provider="fixture"',
        'sandbox_mode="read-only"',
        ...(mode === 'compact' ? ['model_auto_compact_token_limit=16000'] : []),
        '[features]',
        'apps=false',
        'plugins=false',
        'remote_plugin=false',
        '[model_providers.fixture]',
        'name="fixture"',
        'base_url="' + url + '/v1"',
        'wire_api="responses"',
        '[analytics]',
        'enabled=false',
        '[mcp_servers.fixture]',
        'command=' + JSON.stringify(process.execPath),
        'args=' + JSON.stringify(args),
      ].join('\n'),
    );
  }

  const cmd = claude
    ? 'claude'
    : client === 'bundled'
      ? '/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex'
      : 'codex';
  const version = spawnSync(cmd, ['--version'], {
    cwd,
    env,
    timeout: 5000,
    encoding: 'utf8',
    maxBuffer: 4096,
  });
  const match = version.stdout
    ?.trim()
    .match(claude ? /^(\d+\.\d+\.\d+) \(Claude Code\)$/ : /^codex-cli (\d+\.\d+\.\d+(?:-alpha\.[\d.]+)?)$/);
  if (version.status !== 0 || !match) throw Error();

  async function launch(prompt, session) {
    signal.throwIfAborted();
    const params = claude
      ? [
          '-p',
          '--no-chrome',
          '--setting-sources',
          '',
          '--settings',
          JSON.stringify({ hooks }),
          '--strict-mcp-config',
          '--mcp-config',
          JSON.stringify({ mcpServers: { fixture } }),
          '--tools',
          '',
          '--allowedTools',
          'mcp__fixture__wait',
          '--model',
          'claude-sonnet-4-6',
          ...(!persist ? ['--no-session-persistence'] : []),
          ...(session ? ['--resume', session] : []),
          prompt,
        ]
      : [
          'exec',
          '--skip-git-repo-check',
          ...(!session ? ['--no-read-memories', '--no-subagents'] : []),
          '--web-search',
          'disabled',
          '--sandbox',
          'read-only',
          '--dangerously-bypass-hook-trust',
          ...(!persist ? ['--ephemeral'] : []),
          ...(session ? ['resume', '--skip-git-repo-check', session] : []),
          prompt,
        ];
    return new Promise((resolve) => {
      const child = spawn(cmd, params, { cwd, env, detached: true, stdio: 'ignore' });
      const stop = () => {
        if (child.pid && child.exitCode === null) {
          try {
            process.kill(-child.pid, 'SIGKILL');
          } catch (err) {
            if (err.code !== 'ESRCH') throw err;
          }
        }
      };
      const timer = setTimeout(stop, 25000);
      signal.addEventListener('abort', stop, { once: true });
      child.on('error', () => resolve(null));
      child.on('close', (code) => {
        clearTimeout(timer);
        signal.removeEventListener('abort', stop);
        resolve(code);
      });
    });
  }
  return { launch, version: match[1] };
}

module.exports = { profile };
