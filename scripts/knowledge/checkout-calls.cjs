'use strict';

const { endpoint } = require('../graphify/selectors.cjs');
const { inventory } = require('../graphify/source.cjs');

function compare(map, root) {
  const { Methods, Calls } = inventory(root, 'audit');
  const ids = new Map(map.nodes.map(node => [node.id, node]));
  if (ids.size !== map.nodes.length || !Methods?.length) throw new Error('Invalid declarations');
  const targets = new Set(Methods.map(method => endpoint(map, method)));
  const pairKey = (from, to) => JSON.stringify([from, to]);
  const siteKey = (file, line) => JSON.stringify([file, line]);
  const wanted = new Map();
  let fields = 0;
  for (const call of Calls ?? []) {
    const from = endpoint(map, call.From);
    const to = endpoint(map, call.To);
    const pair = pairKey(from, to);
    if (!wanted.has(pair)) wanted.set(pair, new Set());
    wanted.get(pair).add(siteKey(call.From.File, 'L' + call.Line));
    if (call.Field) fields++;
  }

  let spurious = 0;
  for (const edge of map.links) {
    if (edge.relation !== 'calls') continue;
    const from = ids.get(edge.source);
    const to = ids.get(edge.target);
    if (!from || !to) throw new Error('Missing call endpoint');
    if (!targets.has(edge.target) && !edge.target.startsWith('journal_checkout_')) continue;
    if (!from.source_file?.startsWith('internal/webui/')
        && !edge.source_file?.startsWith('internal/webui/')) continue;
    const pair = pairKey(edge.source, edge.target);
    if (wanted.get(pair)?.has(siteKey(edge.source_file, edge.source_location))) wanted.delete(pair);
    else spurious++;
  }
  const missing = wanted.size;
  return {
    name: 'Checkout calls · ' + fields + ' field · ' + missing + ' missing · ' + spurious
      + ' spurious · 0 unresolved',
    status: missing || spurious ? 'mismatch' : 'present',
  };
}

module.exports = { compare };
