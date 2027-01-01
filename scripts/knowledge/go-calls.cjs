'use strict';

const { endpoint } = require('../graphify/selectors.cjs');
const { inventory } = require('../graphify/source.cjs');

function compare(map, root) {
  const { Checkout, Learning } = inventory(root, 'audit');
  const ids = new Map(map.nodes.map(node => [node.id, node]));
  if (ids.size !== map.nodes.length || !Checkout.Methods?.length || !Learning.Calls?.length) {
    throw new Error('Invalid Go call inventory');
  }
  const targets = new Set(Checkout.Methods.map(method => endpoint(map, method)));
  return [
    check(map, ids, Checkout.Calls, 'Checkout calls', 'internal/webui/',
      node => targets.has(node.id) || node.id.startsWith('journal_checkout_')),
    check(map, ids, Learning.Calls, 'Learning calls · ' + Learning.Calls.length + ' sites',
      'internal/connection/', node => /^internal\/(delivery|repair|journal)\//.test(node.source_file)),
  ];
}

// Graphify can group repeated calls in one relationship. Accept any real
// primary site and check every additional location the graph claims.
function check(map, ids, calls, name, caller, matchesTarget) {
  const pairKey = (from, to) => JSON.stringify([from, to]);
  const siteKey = (file, line) => JSON.stringify([file, line]);
  const wanted = new Map();
  let fields = 0;
  for (const call of calls ?? []) {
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
    if (!matchesTarget(to)) continue;
    const locations = [edge, ...(edge.also_seen ?? [])];
    if (!from.source_file?.startsWith(caller)
        && !locations.some(loc => loc.source_file?.startsWith(caller))) continue;
    const pair = pairKey(edge.source, edge.target);
    const sites = wanted.get(pair);
    if (sites && locations.every(loc => sites.has(siteKey(loc.source_file, loc.source_location)))) {
      wanted.delete(pair);
    } else {
      spurious++;
    }
  }
  const missing = wanted.size;
  return {
    name: name + ' · ' + fields + ' field · ' + missing + ' missing · ' + spurious
      + ' spurious · 0 unresolved',
    status: missing || spurious ? 'mismatch' : 'present',
  };
}

module.exports = { compare };
