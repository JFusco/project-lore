'use strict';

const { execFileSync } = require('node:child_process');

const files = new Set([
  'graphify-out/graph.json',
  'graphify-out/graph.html',
  'graphify-out/GRAPH_REPORT.md',
  'graphify-out/.graphify_analysis.json',
]);

function changedPaths(range, run = execFileSync) {
  return run('git', ['diff', '--name-only', '--no-renames', '-z', range], { encoding: 'utf8' })
    .split('\0').filter(Boolean);
}

function isMapInput(file) {
  return [
    'go.mod', 'go.sum', 'internal/event/v1.schema.json', '.graphifyignore', '.gitignore',
    '.github/graphify-requirements.txt', 'scripts/knowledge/checkout-calls.cjs',
  ].includes(file)
    || file.startsWith('scripts/graphify/')
    || (/^(cmd|internal)\/.*\.go$/.test(file)
      && !file.endsWith('_test.go') && !/\/(testdata|fixtures|generated|private)\//.test(file));
}

function mapOnly(paths) {
  return paths.length > 0 && paths.every(file => files.has(file));
}

module.exports = { files, changedPaths, isMapInput, mapOnly };
