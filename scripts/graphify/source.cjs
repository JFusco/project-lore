'use strict';

const { execFileSync } = require('node:child_process');
const { mkdtempSync, realpathSync, rmSync } = require('node:fs');
const { tmpdir } = require('node:os');
const path = require('node:path');
const { git } = require('../knowledge/git.cjs');

// Both readers need exactly the stamped source. Give extraction a disposable
// checkout without prior map files, cached edges, local edits or ignored inputs.
function withSource(commit, use) {
  if (!/^[0-9a-f]{40}$/.test(commit)) throw new Error('Invalid source revision');
  const temp = realpathSync(mkdtempSync(path.join(tmpdir(), 'lore-source-')));
  try {
    const root = path.join(temp, 'project-lore');
    git(process.cwd(), 'clone', '--local', '--shared', '--no-checkout', '--quiet', '--', '.', root);
    git(root, 'checkout', '--detach', '--quiet', commit);
    rmSync(path.join(root, 'graphify-out'), { recursive: true, force: true });
    return use(root);
  } finally {
    rmSync(temp, { recursive: true, force: true });
  }
}

function inventory(root, mode) {
  const data = execFileSync(path.resolve(__dirname, '../go'),
    ['run', '-mod=readonly', './scripts/graphify/calls', mode, root], {
      encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'], timeout: 180000,
      env: { ...process.env, GOPROXY: 'off', GOENV: 'off', GOFLAGS: '', GOPACKAGESDRIVER: 'off' },
    });
  return JSON.parse(data);
}

module.exports = { withSource, inventory };
