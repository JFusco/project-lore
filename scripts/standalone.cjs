'use strict';

// Read-only candidate check. Live attestations stay with the operator.
// A successful rehearsal cannot authorize a release.
const { execFileSync, spawnSync } = require('node:child_process');
const { checkArtifacts } = require('./graphify/artifacts.cjs');
const { qualify } = require('./knowledge/map.cjs');
const { git } = require('./knowledge/git.cjs');

const rows = [
  ['Lesson effectiveness', ['TestPilot', 'TestPilotSchedule', 'TestPilotComparison', 'TestPilotBlindScoring', 'TestLaterApplication', 'TestRootOutcome', 'TestWitness', 'TestWitnessID', 'TestWitnessNotice', 'TestRun', 'TestLateAttribution', 'TestVerificationOnce', 'TestVerificationControls'], 'independent matched tasks on every receiver'],
  ['Automatic capture', ['TestReviewPairing', 'TestReviewPlanResearch', 'TestLiveStopRestart', 'TestDesktopDriftAcrossReopen', 'TestSeedOverlappingLive', 'TestEnrollmentLifecycle', 'TestForgottenDataCannotReturnFromBackup'], 'ordinary prompts, exchanges, Stop, reopen and removal per host'],
  ['Automatic handoffs', ['TestHandoffSettlement', 'TestHandoffCombined', 'TestHandoffUnconfirmedDecline', 'TestReceiverHandoff', 'TestHandoffDecisions', 'TestHandoffContinueRevalidates', 'TestHandoffReconciliation'], 'automatic offers, explicit Continue and no replay in all directions'],
  ['Automatic injection', ['TestRoot', 'TestFirstRequest', 'TestDeliveryGates', 'TestPromptCurrentFiles', 'TestPinnedLayout', 'TestVisibleDecision', 'TestPriorInvisibleReview'], 'one exact context in the original request per host'],
];

function candidate() {
  if (git('.', 'status', '--porcelain=v1', '--untracked-files=all').trim()) throw Error('Clean checkout required');
  return git('.', 'rev-parse', 'HEAD').trim();
}

// Treat only the named, completed top-level controls as coverage. A
// skipped or TODO test is not a pass even when the test runner succeeds.
const required = [
  'Desktop fixture separates prompt output, request timing and late echo',
  'Desktop fixture closes on late, delegated or repeated submit',
];

async function checkTransport(events) {
  const missing = new Set(required);
  const failed = [];
  for await (const { type, data } of events) {
    if (type !== 'test:pass' && type !== 'test:fail') continue;
    if (data.skip || data.todo || type === 'test:fail') {
      failed.push(data.name);
    } else if (data.nesting === 0) {
      missing.delete(data.name);
    }
  }
  return { missing: [...missing].filter(name => !failed.includes(name)), failed };
}

async function main() {
  const head = candidate();
  const results = [];
  const map = JSON.parse(git('.', 'show', head + ':graphify-out/graph.json'));
  const graph = qualify(map, head);
  let exportsMatch = true;
  try { checkArtifacts('.', map); } catch { exportsMatch = false; }
  const ok = graph.status === 'checked' && exportsMatch;
  results.push({ check: 'Graphify', status: ok ? 'checked locally' : 'blocked', graph, exportsMatch });
  const names = rows.flatMap(row => row[1]);
  const options = {
    env: { ...process.env, GOPROXY: 'off', GOWORK: 'off' }, encoding: 'utf8', maxBuffer: 16 << 20,
  };
  execFileSync('./scripts/build-web', [], { ...options, stdio: ['ignore', 2, 'inherit'] });
  const transport = await checkTransport(require('node:test').run({
    files: ['scripts/transport/desktop.test.cjs', 'scripts/transport/evidence.test.cjs'],
  }));
  for (const name of [...transport.failed, ...transport.missing]) {
    console.error('Incomplete transport check', name);
    process.exitCode = 1;
  }
  const go = spawnSync('./scripts/go', ['test', '-count=1', '-json', './internal/...',
    '-run', '^(' + names.join('|') + ')$'], { ...options, stdio: ['ignore', 'pipe', 'pipe'] });
  if (go.error || go.status === null) throw Error('Go tests could not run');
  const events = go.stdout.trim().split('\n').map(line => JSON.parse(line));
  const hasAction = (test, action) => events.some(e =>
    e.Action === action && (e.Test === test || e.Test?.startsWith(test + '/')));
  for (const [check, tests, needs] of rows) {
    const failed = tests.filter(t => hasAction(t, 'fail'));
    const missing = tests.filter(t => !failed.includes(t) &&
      (!events.some(e => e.Test === t && e.Action === 'pass') || hasAction(t, 'skip')));
    if (check === 'Automatic injection') {
      failed.push(...transport.failed);
      missing.push(...transport.missing);
    }
    const fixtureChecks = tests.length + (check === 'Automatic injection' ? required.length : 0);
    results.push({ check, status: 'unqualified', fixtureChecks, missing, failed, needs });
    if (missing.length || failed.length) process.exitCode = 1;
  }
  if (candidate() !== head) throw Error('Candidate changed');
  console.log(JSON.stringify({ version: 1, head, mode: 'offline', results, release: 'hold' }, null, 2));
  if (!ok || go.status !== 0) process.exitCode = go.status || 1;
}

module.exports = { checkTransport, required };

if (require.main === module) main().catch(() => {
  console.error('Candidate unavailable or checks failed. Run verification on a clean checkout. Release held.');
  process.exitCode = 1;
});
