'use strict';

const { execFileSync } = require('node:child_process');
const { appendFileSync, copyFileSync, mkdirSync, readFileSync, writeFileSync } = require('node:fs');
const { files, changedPaths, isMapInput, mapOnly } = require('./map-files.cjs');
const path = require('node:path');
const { checkArtifacts } = require('./artifacts.cjs');
const { detailHtml } = require('./detail-html.cjs');
const { withSource } = require('./source.cjs');
const { resolveFields } = require('./selectors.cjs');
const { compare } = require('../knowledge/go-calls.cjs');

function refreshNeeded(source, head, git = execFileSync) {
  if (source === head) return false;
  if (!/^[a-f0-9]{40}$/.test(source || '')) return true;
  try {
    git('git', ['merge-base', '--is-ancestor', source, head], { stdio: 'ignore' });
  } catch (error) {
    if (error.status === 1 || error.status === 128) return true;
    throw error;
  }
  return changedPaths(source + '..' + head, git).some(isMapInput);
}

function mappedCommit() {
  try {
    return JSON.parse(readFileSync('graphify-out/graph.json', 'utf8')).built_at_commit;
  } catch (error) {
    if (error.code === 'ENOENT') return null;
    throw error;
  }
}

// Extract from the committed Go allowlist without invoking model providers.
function rebuildMap(head) {
  withSource(head, root => {
    const options = {
      cwd: root, stdio: 'inherit',
      env: { ...process.env, GRAPHIFY_SKIP_HOOK: '1', GRAPHIFY_VIZ_NODE_LIMIT: '100000' },
    };
    execFileSync('graphify', ['extract', '.', '--code-only', '--force'], options);
    const graph = path.join(root, 'graphify-out/graph.json');
    const map = JSON.parse(readFileSync(graph, 'utf8'));
    if (map.built_at_commit !== head) throw new Error('Wrong extraction revision');
    resolveFields(map, root);
    writeFileSync(graph, JSON.stringify(map));
    // Recompute the report, communities and HTML from the resolved graph.
    execFileSync('graphify', ['cluster-only', '.', '--no-label'], options);
    const result = JSON.parse(readFileSync(graph, 'utf8'));
    if (result.built_at_commit !== head || result.graph?.schema_version !== 1
        || compare(result, root).some(check => check.status !== 'present')) {
      throw new Error('Go call mismatch');
    }
    const html = path.join(root, 'graphify-out/graph.html');
    writeFileSync(html, detailHtml(readFileSync(html, 'utf8')));
    checkArtifacts(root, result);
    mkdirSync('graphify-out', { recursive: true });
    for (const file of files) copyFileSync(path.join(root, file), file);
  });
}

function refresh(head) {
  if (!refreshNeeded(mappedCommit(), head)) {
    console.log('The tracked Graphify map covers the current source.');
    return false;
  }

  if (changedPaths('HEAD').length) throw new Error('Refresh requires a clean checkout');
  rebuildMap(head);
  // Include newly created outputs in the very first publication diff.
  execFileSync('git', ['add', '--intent-to-add', '--', ...files]);
  const paths = changedPaths('HEAD');
  if (!mapOnly(paths) || mappedCommit() !== head) {
    throw new Error('Graphify output must be confined to tracked map files and identify the checked-out revision.');
  }
  return true;
}

if (require.main === module) {
  const head = execFileSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8' }).trim();
  const checking = process.argv[2] === '--check';
  const result = checking ? refreshNeeded(mappedCommit(), head) : refresh(head);
  const output = (checking ? 'needed=' : 'changed=') + result + '\n';
  if (process.env.GITHUB_OUTPUT) appendFileSync(process.env.GITHUB_OUTPUT, output);
  else process.stdout.write(output);
}

module.exports = { refreshNeeded, rebuildMap };
