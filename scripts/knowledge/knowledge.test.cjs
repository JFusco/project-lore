'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const { spawnSync } = require('node:child_process');
const { git } = require('./git.cjs');

function fixture(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'lore-knowledge-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const source = path.join(dir, 'source');
  const reader = path.join(dir, 'reader');
  fs.mkdirSync(source);
  git(source, 'init', '-q', '-b', 'main');
  function put(file, body) {
    const name = path.join(source, file);
    fs.mkdirSync(path.dirname(name), { recursive: true });
    fs.writeFileSync(name, body);
  }
  function commit(cwd = source) {
    git(cwd, 'add', '--all');
    git(
      cwd,
      '-c',
      'user.name=Fixture',
      '-c',
      'user.email=test@example.invalid',
      'commit',
      '-qm',
      'update',
    );
    return git(cwd, 'rev-parse', 'HEAD');
  }
  function run(code, tool, ...args) {
    const result = spawnSync(process.execPath, [path.join(__dirname, tool + '.cjs'), ...args], {
      cwd: source,
      encoding: 'utf8',
      env: { PATH: process.env.PATH },
    });
    assert.equal(result.status, code, result.stderr + result.stdout);
    if (code) assert(!result.stderr.includes(dir));
    return result.stdout;
  }
  put('wiki/INDEX.md', '[Topic](topic.md)');
  put('wiki/topic.md', '[Home](INDEX.md)');
  put('graphify-out/graph.json', '{}');
  put('cmd/demo/main.go', 'package main');
  commit();
  return { source, reader, put, commit, run };
}

test('reader fast-forwards twice, preserving backlinks and private vault settings', (t) => {
  const { reader, put, commit, run } = fixture(t);
  run(0, 'reader', 'init', reader);
  const vault = path.join(reader, 'wiki');
  fs.mkdirSync(path.join(vault, '.obsidian'));
  const setting = path.join(vault, '.obsidian', 'workspace.json');
  fs.writeFileSync(setting, 'local');
  for (const value of ['first', 'second']) {
    put('wiki/topic.md', value + ' [Home](INDEX.md)');
    const head = commit();
    run(0, 'reader', 'update', reader);
    run(0, 'reader', 'update', reader);
    assert.equal(git(reader, 'rev-parse', 'HEAD'), head);
    assert.deepEqual(fs.readdirSync(reader).sort(), ['.git', 'graphify-out', 'wiki']);
    assert.equal(fs.readFileSync(path.join(vault, 'topic.md'), 'utf8'), value + ' [Home](INDEX.md)');
    assert.equal(fs.readFileSync(path.join(vault, 'INDEX.md'), 'utf8'), '[Topic](topic.md)');
    assert.equal(fs.readFileSync(setting, 'utf8'), 'local');
  }
  put('wiki/.obsidian/workspace.json', 'incoming');
  commit();
  run(1, 'reader', 'update', reader);
  assert.equal(fs.readFileSync(setting, 'utf8'), 'local');
});

test('reader refuses existing destinations, local edits and divergent history', (t) => {
  const { source, reader, put, commit, run } = fixture(t);
  run(1, 'reader', 'init', path.join(source, 'reader'));
  run(0, 'reader', 'init', reader);
  run(1, 'reader', 'init', reader);
  const topic = path.join(reader, 'wiki', 'topic.md');
  fs.writeFileSync(topic, 'keep this');
  put('wiki/topic.md', 'incoming');
  commit();
  run(1, 'reader', 'update', reader);
  assert.equal(fs.readFileSync(topic, 'utf8'), 'keep this');
  const local = commit(reader);
  run(1, 'reader', 'update', reader);
  assert.equal(git(reader, 'rev-parse', 'HEAD'), local);
  assert.equal(fs.readFileSync(topic, 'utf8'), 'keep this');
});

test('committed graph separates removed calls, coverage gaps and stale inputs', (t) => {
  const { source, put, commit, run } = fixture(t);
  const entry = 'internal_cli_ui_uicommand',
    local = 'internal_webui_review_local',
    recent = 'internal_webui_page_recent';
  const call = (source, target) => ({ source, target, relation: 'calls' });
  const links = [
    call(entry, local),
    call(local, recent),
    call('webui_app_review', 'journal_checkout_decide'),
    call('webui_app_detail', 'journal_checkout_reviewdetail'),
  ];
  const nodes = [...new Set(links.flatMap((edge) => [edge.source, edge.target]))].map((id) => ({ id }));
  const built_at_commit = git(source, 'rev-parse', 'HEAD');
  function publish(schema_version = 1) {
    put('graphify-out/graph.json', JSON.stringify({ graph: { schema_version }, built_at_commit, nodes, links }));
    commit();
  }
  publish();
  assert.match(run(0, 'map'), /removed +uiCommand → recent/);
  publish(2);
  assert.equal(run(1, 'map'), '');
  links.pop();
  links.push(call(entry, recent));
  publish();
  const partial = run(1, 'map');
  assert.match(partial, /unexpected +uiCommand → recent/);
  assert.match(partial, /missing +detail → Checkout.ReviewDetail/);
  put('cmd/demo/main.go', 'package changed');
  commit();
  const stale = run(1, 'map');
  assert.match(stale, /stale/);
  assert(!stale.includes('uiCommand'));
});

test('optional standards shortcut pins read and search to the same current, applicable bytes', (t) => {
  const { source, put, commit, run } = fixture(t);
  assert.equal(run(1, 'standards', source, 'react@19'), '');
  assert.equal(run(2, 'standards', source, 'private query'), '');
  put(
    'scripts/brain.mjs',
    [
      "import {createHash} from 'node:crypto';",
      'const [op,...args]=process.argv.slice(2);',
      'const get=key=>args[args.indexOf(key)+1];',
      "const snapshot=get('--snapshot'),path='knowledge/react/ui.md',text='Approved standard';",
      "const contentSha256=createHash('sha256').update(text).digest('hex');",
      "const version=get('--versions');",
      "const target={path,contentSha256,applicability:'React',freshness:{status:'current'},versionFit:{status:version==='react@18'?'incompatible':'matched'}};",
      "const currentStatus={mainRevision:snapshot,outcome:version==='react@17'?'superseded':'unchanged',target};",
      "if(op==='search'&&get('--query')==='react')console.log(JSON.stringify({version:1,snapshot,results:[{path,contentSha256}]}));",
      "else if(op==='read'&&get('--path')===path&&args.includes('--current-status'))console.log(JSON.stringify({version:1,snapshot,path,text:version==='react@16'?'changed':text,contentSha256,currentStatus}));",
    ].join('\n'),
  );
  const head = commit();
  const result = JSON.parse(run(0, 'standards', source, 'react@19'));
  assert.equal(result.snapshot, head);
  assert.equal(result.path, 'knowledge/react/ui.md');
  assert.equal(result.text, 'Approved standard');
  assert.equal(result.versionFit, 'matched');
  for (const version of ['react@16', 'react@17', 'react@18'])
    assert.equal(run(1, 'standards', source, version), '');
});
