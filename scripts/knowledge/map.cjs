'use strict';

const { withSource } = require('../graphify/source.cjs');
const { compare } = require('./checkout-calls.cjs');
const { git } = require('./git.cjs');
const { refreshNeeded } = require('../graphify/refresh.cjs');

// These are observations to check against Go source when the UI changes.
// The receiver of a method call is not always resolved by the extractor.
const entry = 'internal_cli_ui_uicommand';
const local = 'internal_webui_review_local';
const recent = 'internal_webui_page_recent';
const expected = [
  [entry, local, 'uiCommand → Local', true],
  [local, recent, 'Local → recent', true],
  [entry, recent, 'uiCommand → recent', false],
  ['webui_app_review', 'journal_checkout_decide', 'review → Checkout.Decide', true],
  ['webui_app_queue', 'journal_checkout_drafts', 'queue → Checkout.Drafts', true],
  ['webui_app_detail', 'journal_checkout_reviewdetail', 'detail → Checkout.ReviewDetail', true],
];

function qualify(map, head) {
  if (map.graph?.schema_version !== 1) throw new Error('Unsupported graph version');
  const source = map.built_at_commit;
  if (!/^[0-9a-f]{40}$/.test(source) || !Array.isArray(map.nodes) || !Array.isArray(map.links)) {
    throw new Error('Invalid graph');
  }
  // A docs-only merge can legitimately have a newer commit than the map.
  const exec = (_, args) => git(process.cwd(), ...args);
  if (refreshNeeded(source, head, exec)) return { status: 'stale', source, head, checks: [] };

  const ids = new Set(map.nodes.map((n) => n.id));
  const checks = expected.map(([from, to, name, wanted]) => {
    if (!ids.has(from) || !ids.has(to)) return { name, status: 'missing endpoint' };
    const present = map.links.some(
      (edge) => edge.source === from && edge.target === to && edge.relation === 'calls',
    );
    const status = present ? (wanted ? 'present' : 'unexpected') : wanted ? 'missing' : 'removed';
    return { name, status };
  });
  try {
    checks.push(withSource(source, root => compare(map, root)));
  } catch {
    checks.push({ status: 'unresolved', name: 'Go package load or declaration lookup failed' });
  }
  const ok = checks.every((check) => ['present', 'removed'].includes(check.status));
  return { status: ok ? 'checked' : 'partial', source, head, checks };
}

if (require.main === module) {
  if (process.argv.length !== 2) {
    console.error('Usage: node scripts/knowledge/map.cjs');
    process.exitCode = 2;
  } else {
    try {
      const head = git(process.cwd(), 'rev-parse', 'HEAD');
      const map = JSON.parse(git(process.cwd(), 'show', head + ':graphify-out/graph.json'));
      const result = qualify(map, head);
      console.log('Map', result.source, '·', result.status);
      for (const check of result.checks) console.log(check.status.padEnd(18), check.name);
      if (result.status !== 'checked') {
        console.log('Verify relationships in source. Do not infer a missing call from this map.');
        process.exitCode = 1;
      }
    } catch {
      console.error('Committed code map unavailable.');
      process.exitCode = 1;
    }
  }
}

module.exports = { qualify };
