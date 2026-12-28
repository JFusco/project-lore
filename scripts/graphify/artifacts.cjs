'use strict';

const { readFileSync } = require('node:fs');
const path = require('node:path');

// Graphify clusters an undirected graph, but call receipts preserve the
// original direction. Check the actual exported data after clustering.
function checkArtifacts(root, map) {
  const read = file => readFileSync(path.join(root, 'graphify-out', file), 'utf8');
  const { communities } = JSON.parse(read('.graphify_analysis.json'));
  const html = read('graph.html');
  const report = read('GRAPH_REPORT.md');
  const nodes = JSON.parse(/^const RAW_NODES = (\[.*\]);$/m.exec(html)[1]);
  const edges = JSON.parse(/^const RAW_EDGES = (\[.*\]);$/m.exec(html)[1]);
  const equal = (a, b) => JSON.stringify(a.map(x => JSON.stringify(x)).sort())
    === JSON.stringify(b.map(x => JSON.stringify(x)).sort());
  const assignments = Object.entries(communities).flatMap(([group, ids]) => ids.map(id => [id, group]));
  const summary = /\b\d+ nodes · \d+ edges · \d+ communities\b/.exec(report)?.[0];
  const counts = map.nodes.length + ' nodes · ' + map.links.length + ' edges · '
    + Object.keys(communities).length + ' communities';
  if (!equal(map.nodes.map(n => [n.id, String(n.community)]), assignments)
      || !equal(map.nodes.map(n => n.id), nodes.map(n => n.id))
      || !equal(map.links.map(e => [e.source, e.target, e.relation]), edges.map(e => [e.from, e.to, e.label]))
      || !report.includes("Built from commit: `" + map.built_at_commit.slice(0, 8))
      || summary !== counts) {
    throw new Error('Graphify outputs disagree');
  }
}

module.exports = { checkArtifacts };
