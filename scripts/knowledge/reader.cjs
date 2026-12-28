'use strict';

const fs = require('node:fs');
const path = require('node:path');
const { git } = require('./git.cjs');

const { files: mapFiles } = require('../graphify/map-files.cjs');

const include = ['/wiki/', '/graphify-out/'];
const entry = 'wiki/INDEX.md';
const map = 'graphify-out/graph.json';

function ensure(condition) {
  if (!condition) throw new Error('Unsafe reader update');
}

function checkTree(source, commit) {
  // Prevent a checkout from writing through a link or claiming local vault settings.
  const files = new Set();
  const tree = git(source, 'ls-tree', '-rz', commit, '--', 'wiki', 'graphify-out');
  for (const line of tree.split('\0').filter(Boolean)) {
    const file = line.slice(line.indexOf('\t') + 1);
    ensure(/^100644 blob /.test(line) && !file.toLowerCase().split('/').includes('.obsidian'));
    ensure(file.startsWith('wiki/') || mapFiles.has(file));
    files.add(file);
  }
  ensure(files.has(entry) && files.has(map));
}

function clean(reader, source) {
  const run = (...args) => git(reader, ...args);
  ensure(fs.lstatSync(path.join(reader, '.git')).isDirectory());
  ensure(run('config', '--local', '--get', 'lore.reader') === source);
  ensure(run('remote', 'get-url', 'origin') === source);
  ensure(run('symbolic-ref', 'HEAD') === 'refs/heads/main');
  ensure(run('sparse-checkout', 'list') === include.join('\n'));
  ensure(run('config', '--bool', 'core.sparseCheckoutCone') === 'false');
  const changes = run('status', '--porcelain=v1', '-z', '--untracked-files=all', '--ignored');
  for (const row of changes.split('\0').filter(Boolean)) {
    // Only the vault's untracked settings may vary between syncs.
    ensure(/^(?:\?\?|!!) wiki\/\.obsidian\//.test(row));
  }
  ensure(fs.readdirSync(reader).every((name) => ['.git', 'wiki', 'graphify-out'].includes(name)));
  ensure(
    fs.lstatSync(path.join(reader, entry)).isFile() && fs.lstatSync(path.join(reader, map)).isFile(),
  );
}

function sync(action, destination) {
  const source = fs.realpathSync(process.cwd());
  ensure(git(source, 'rev-parse', '--show-prefix') === '');
  const target = git(source, 'rev-parse', '--verify', 'refs/heads/main^{commit}');
  checkTree(source, target);
  const dir = path.resolve(destination);
  const reader = path.join(fs.realpathSync(path.dirname(dir)), path.basename(dir));
  ensure(reader !== source && !reader.startsWith(source + path.sep));
  const run = (...args) => git(reader, ...args);
  if (action === 'init') {
    // A failed initialization never cleans or reuses an existing directory.
    fs.mkdirSync(reader, { mode: 0o700 });
    git(
      source,
      'clone',
      '--no-local',
      '--no-checkout',
      '--no-tags',
      '--single-branch',
      '--branch',
      'main',
      '--',
      source,
      reader,
    );
    ensure(run('rev-parse', 'HEAD') === target);
    run('sparse-checkout', 'set', '--no-cone', ...include);
    run('checkout', '--no-overwrite-ignore', 'main');
    run('config', '--local', 'lore.reader', source);
  } else {
    ensure(action === 'update' && fs.lstatSync(reader).isDirectory());
    clean(reader, source);
    run('fetch', '--no-tags', 'origin', 'refs/heads/main');
    ensure(run('rev-parse', 'FETCH_HEAD') === target);
    run('merge-base', '--is-ancestor', 'HEAD', target);
    clean(reader, source);
    run('merge', '--ff-only', '--no-overwrite-ignore', target);
  }
  ensure(run('rev-parse', 'HEAD') === target);
  clean(reader, source);
  return target;
}

if (require.main === module) {
  const [action, destination, ...extra] = process.argv.slice(2);
  if (!['init', 'update'].includes(action) || !destination || extra.length) {
    console.error('Usage: node scripts/knowledge/reader.cjs init|update DIRECTORY');
    process.exitCode = 2;
  } else {
    try {
      console.log('Reader ready at', sync(action, destination));
    } catch {
      console.error(
        'Reader unavailable. Check the local source, destination, sparse selection, edits and history.',
      );
      process.exitCode = 1;
    }
  }
}
