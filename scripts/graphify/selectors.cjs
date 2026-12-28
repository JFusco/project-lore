'use strict';

const { inventory } = require('./source.cjs');

// Identify declarations by their exact source coordinates. Names alone
// cannot distinguish methods on unrelated types in the same package.
function endpoint(map, declaration) {
  const matches = map.nodes.filter(node => node.source_file === declaration.File
    && node.source_location === 'L' + declaration.Line && node.label === declaration.Label);
  if (matches.length !== 1 || !matches[0].id) throw new Error('Unresolved Go declaration');
  return matches[0].id;
}

function resolveFields(map, root) {
  if (map.graph?.schema_version !== 1 || !Array.isArray(map.links) || !Array.isArray(map.nodes)) {
    throw new Error('Unsupported map');
  }
  for (const call of inventory(root, 'fields').Calls ?? []) {
    const source = endpoint(map, call.From);
    const target = endpoint(map, call.To);
    if (map.links.some(edge => edge.source === source && edge.target === target
      && edge.relation === 'calls')) continue;
    map.links.push({
      source, target, relation: 'calls', _origin: 'ast', context: 'call',
      confidence: 'EXTRACTED', confidence_score: 1, weight: 1,
      source_file: call.From.File, source_location: 'L' + call.Line,
    });
  }
}

module.exports = { resolveFields, endpoint };
