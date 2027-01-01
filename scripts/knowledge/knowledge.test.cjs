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
      env: {
        PATH: process.env.PATH, HOME: process.env.HOME,
        GOCACHE: process.env.GOCACHE, GOPATH: process.env.GOPATH,
      },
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

test('committed graph checks concrete receivers, omissions, stale inputs and package failures', (t) => {
  const { source, put, commit, run } = fixture(t);
  const ui = 'internal/webui/page.go', journal = 'internal/journal/state.go';
  put('go.mod', 'module example.test/probe\n\ngo 1.25\n');
  put(journal, [
    'package journal',
    'type Checkout struct{}',
    'func (*Checkout) Decide() {}',
    'func (*Checkout) Drafts() {}',
    'func (*Checkout) ReviewDetail() {}',
    'type Other struct{}',
    'func (*Other) Decide() {}',
  ].join('\n'));
  const program = [
    'package webui',
    'import j "example.test/probe/internal/journal"',
    'type Holds struct { checkout *j.Checkout }',
    'type App struct { Holds; other *j.Other; current interface{Decide()} }',
    'func (a App) review() { a.checkout.Decide() }',
    'func (a App) queue() { a.checkout.Drafts() }',
    'func (a App) detail() {',
    '  a.checkout.ReviewDetail(); a.checkout.ReviewDetail()',
    '  a.checkout.ReviewDetail()',
    '}',
    'func (a App) second() { a.other.Decide() }',
    'func (a App) indirect() { a.current.Decide() }',
  ].join('\n');
  put(ui, program);
  const connection = 'internal/connection/turn.go';
  const operator = 'internal/connection/operator.go';
  put(operator, [
    'package connection',
    'import "example.test/probe/internal/journal"',
    'type client struct { checkout journal.Checkout }',
    'func exercise(c client, current journal.Checkout) {',
    '  c.checkout.Decide()',
    '  current.ReviewDetail()',
    '}',
  ].join('\n'));
  const delivery = 'internal/delivery/root.go', repair = 'internal/repair/controller.go';
  put(delivery, [
    'package delivery',
    'type Root struct{}',
    'func (*Root) PrepareOutcome() {}',
    'func (*Root) CloseWindow() {}',
    'func Start() {}',
  ].join('\n'));
  put(repair, 'package repair\nfunc RunPrepared() {}');
  put(connection, [
    'package connection',
    'import d "example.test/probe/internal/delivery"',
    'import "example.test/probe/internal/repair"',
    'type session struct { receiver *d.Root; other interface{ CloseWindow() } }',
    'type host struct { s *session }',
    'func admit(s *session) {',
    '  d.Start()',
    '  (s.receiver).PrepareOutcome()',
    '  s.receiver.CloseWindow()',
    '  repair.RunPrepared()',
    '}',
    'func (h host) serve() {',
    '  defer func() { h.s.receiver.CloseWindow() }()',
    '  h.s.other.CloseWindow()',
    '}',
  ].join('\n'));
  let built_at_commit = commit();
  const entry = 'internal_cli_ui_uicommand',
    local = 'internal_webui_review_local',
    recent = 'internal_webui_page_recent';
  const method = (id, label, source_file, line) =>
    ({ id, label: '.' + label + '()', source_file, source_location: 'L' + line });
  const nodes = [
    { id: entry }, { id: local }, { id: recent },
    method('webui_app_review', 'review', ui, 5),
    method('webui_app_queue', 'queue', ui, 6),
    method('webui_app_detail', 'detail', ui, 7),
    method('webui_app_second', 'second', ui, 11),
    method('webui_app_indirect', 'indirect', ui, 12),
    method('journal_checkout_decide', 'Decide', journal, 3),
    method('journal_checkout_drafts', 'Drafts', journal, 4),
    method('journal_checkout_reviewdetail', 'ReviewDetail', journal, 5),
    method('journal_other_decide', 'Decide', journal, 7),
    { id: 'admit', label: 'admit()', source_file: connection, source_location: 'L6' },
    method('serve', 'serve', connection, 12),
    { id: 'exercise', label: 'exercise()', source_file: operator, source_location: 'L4' },
    method('prepare', 'PrepareOutcome', delivery, 3),
    method('close', 'CloseWindow', delivery, 4),
    { id: 'start', label: 'Start()', source_file: delivery, source_location: 'L5' },
    { id: 'run', label: 'RunPrepared()', source_file: repair, source_location: 'L2' },
  ];
  const call = (source, target) => ({ source, target, relation: 'calls' });
  const links = [call(entry, local), call(local, recent)];
  // The extractor already found the two package calls and one field call.
  const direct = (target, line) =>
    ({ ...call('admit', target), source_file: connection, source_location: 'L' + line });
  const runPrepared = direct('run', 10);
  links.push(direct('start', 7), runPrepared, direct('close', 9));
  const original = links.length;
  const remove = link => {
    const index = links.indexOf(link);
    assert.notEqual(index, -1);
    links.splice(index, 1);
  };
  const graph = { schema_version: 1 };
  const resolve = () => require('../graphify/selectors.cjs').resolveFields({ graph, nodes, links }, source);
  resolve();
  resolve();
  assert.deepEqual(links.slice(original).map(e => [e.source, e.target, e.source_location]), [
    ['webui_app_review', 'journal_checkout_decide', 'L5'],
    ['webui_app_queue', 'journal_checkout_drafts', 'L6'],
    ['webui_app_detail', 'journal_checkout_reviewdetail', 'L8'],
    ['webui_app_second', 'journal_other_decide', 'L11'],
    ['exercise', 'journal_checkout_decide', 'L5'],
    ['exercise', 'journal_checkout_reviewdetail', 'L6'],
    ['admit', 'prepare', 'L8'],
    ['serve', 'close', 'L13'],
  ]);
  function publish(schema_version = 1) {
    put('graphify-out/graph.json', JSON.stringify({ graph: { schema_version }, built_at_commit, nodes, links }));
    commit();
  }
  publish();
  put(ui, 'uncommitted edit');
  const checked = run(0, 'map');
  assert.match(checked, /· checked$/m);
  assert.match(checked, /removed +uiCommand → recent/);
  assert.match(checked, /5 field · 0 missing · 0 spurious · 0 unresolved/);
  assert.match(checked, /Learning calls · 7 sites · 4 field · 0 missing · 0 spurious/);
  put(ui, program);
  const decision = links.find(e => e.source === 'exercise' && e.target === 'journal_checkout_decide');
  remove(decision);
  publish();
  assert.match(run(1, 'map'), /Learning calls .*1 missing · 0 spurious/);
  links.push(decision);
  const nested = links.find(e => e.source === 'serve');
  remove(nested);
  publish();
  assert.match(run(1, 'map'), /Learning calls .*1 missing · 0 spurious/);
  const dynamic = { ...nested, source_location: 'L14' }; // Same spelling on an interface.
  links.push(dynamic);
  publish();
  assert.match(run(1, 'map'), /Learning calls .*1 missing · 1 spurious/);
  links.push(nested);
  publish();
  assert.match(run(1, 'map'), /Learning calls .*0 missing · 1 spurious/);
  remove(dynamic);
  nested.also_seen = [{ source_file: connection, source_location: 'L14' }];
  publish();
  assert.match(run(1, 'map'), /Learning calls .*1 missing · 1 spurious/);
  delete nested.also_seen;
  remove(runPrepared);
  publish();
  assert.match(run(1, 'map'), /Learning calls .*1 missing · 0 spurious/);
  links.push(runPrepared);
  publish(2);
  assert.equal(run(1, 'map'), '');
  const target = nodes.splice(9, 1)[0];
  assert.throws(resolve, /Unresolved/);
  publish();
  assert.match(run(1, 'map'), /missing endpoint +queue → Checkout.Drafts/);
  nodes.splice(9, 0, target);
  const review = links.find(e => e.source === 'webui_app_review');
  links.push({ ...review, source: 'webui_app_indirect', source_location: 'L12' });
  publish();
  assert.match(run(1, 'map'), /1 spurious/);
  links.pop();
  const detail = links.find(e => e.source === 'webui_app_detail');
  detail.source_location = 'L7';
  publish();
  assert.match(run(1, 'map'), /5 field · 1 missing · 1 spurious/);
  detail.source_location = 'L9';
  publish();
  assert.match(run(0, 'map'), /5 field · 0 missing · 0 spurious/);
  links.push({ ...detail, source_location: 'L8' });
  publish();
  assert.match(run(1, 'map'), /5 field · 0 missing · 1 spurious/);
  links.pop();
  remove(detail);
  links.push(call(entry, recent));
  publish();
  const partial = run(1, 'map');
  assert.match(partial, /unexpected +uiCommand → recent/);
  assert.match(partial, /missing +detail → Checkout.ReviewDetail/);
  assert.match(partial, /5 field · 1 missing · 0 spurious/);
  links.pop();
  links.push(detail);
  put(ui, program.replace('a.checkout.Decide()', 'a.checkout.Missing()'));
  built_at_commit = commit();
  const stale = run(1, 'map');
  assert.match(stale, /stale/);
  assert(!stale.includes('uiCommand'));
  publish();
  assert.match(run(1, 'map'), /unresolved +Go package load/);
});

test('Graphify report counts match the graph exports', (t) => {
  const { checkArtifacts } = require('../graphify/artifacts.cjs');
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'lore-artifacts-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const out = path.join(root, 'graphify-out');
  fs.mkdirSync(out);
  const nodes = [{ id: 'a', community: 0 }, { id: 'b', community: 0 }, { id: 'c', community: 1 }];
  const links = [
    { source: 'a', target: 'b', relation: 'calls' },
    { source: 'b', target: 'c', relation: 'calls' },
  ];
  const revision = 'a'.repeat(40);
  const map = { nodes, links, built_at_commit: revision };
  const edges = links.map(({ source, target, relation }) => ({ from: source, to: target, label: relation }));
  fs.writeFileSync(path.join(out, 'graph.html'), [
    'const RAW_NODES = ' + JSON.stringify(nodes) + ';',
    'const RAW_EDGES = ' + JSON.stringify(edges) + ';',
  ].join('\n'));
  const communities = { 0: ['a', 'b'], 1: ['c'] };
  fs.writeFileSync(path.join(out, '.graphify_analysis.json'), JSON.stringify({ communities }));
  const report = count => fs.writeFileSync(path.join(out, 'GRAPH_REPORT.md'), [
    '## Summary',
    '- ' + count + ' nodes · 2 edges · 2 communities (2 shown, 0 thin omitted)',
    '- Built from commit: `' + revision.slice(0, 8) + '`',
  ].join('\n'));
  report(3);
  assert.doesNotThrow(() => checkArtifacts(root, map));
  report(13);
  assert.throws(() => checkArtifacts(root, map), /Graphify outputs disagree/);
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
