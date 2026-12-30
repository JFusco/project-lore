import test from "node:test";
import assert from "node:assert/strict";
import { membership, visibleLesson, checkedWrite } from "../src/memory/evidence.ts";

const draft = {
  kind: "recovery", state: "approved", reviewed: [3, 4],
  support: [3, 4, 7], latest: { revision: 2, state: "approved", advice: "Check layout" },
};
const checked = { id: 3, outcome: "verified_recovery" };

test("a new contribution is not a source of an older decision", () => {
  assert.equal(membership(draft, checked).joinsReview, true);
  const later = membership(draft, { ...checked, id: 7 });
  assert.equal(later.support, true);
  assert.equal(later.joinsReview, false);
  assert.equal(membership({ ...draft, support: [] }, checked).joinsReview, false);
  assert.equal(membership({ ...draft, latest: undefined }, checked).joinsReview, true);
});

test("missing checks, disputes and exposures stop the connection", () => {
  for (const change of [{ outcome: "inconclusive" }, { outcome: "disputed" },
    { outcome: "baseline_failed" }, { origin: "exposed" }, { application: { version: 1 } }]) {
    const edge = membership(draft, { ...checked, ...change });
    assert.equal(edge.support, false);
    assert.equal(edge.joinsReview, false);
  }
  const decision = { ...draft, kind: "decision", support: null };
  const submitted = { id: 3, outcome: "submitted" };
  assert.equal(membership(decision, submitted).joinsReview, true);
  assert.equal(membership({ ...decision, state: "blocked" }, submitted).joinsReview, false);
});

test("display only a currently available approved version", () => {
  assert.equal(visibleLesson(draft), "Check layout");
  for (const state of ["expired", "suspended", "rejected", "contradicted", "blocked", "collecting"]) {
    assert.equal(visibleLesson({ ...draft, state }), undefined);
    assert.equal(visibleLesson({ ...draft, latest: { ...draft.latest, state } }), undefined);
  }
  assert.equal(visibleLesson({ ...draft, latest: { ...draft.latest, advice: "" } }), undefined);
});

test("only the uniquely linked write opens a review", () => {
  const item = { group: 7, case: 10, call: 1 };
  const write = { turn: 1, operation: "write", call: 1 };
  const session = { client: "claude-code", snapshot: { calls: [write] }, checks: [item] };
  assert.deepEqual(checkedWrite(session, 1), item);
  assert.equal(checkedWrite(session, 2), undefined);
  assert.equal(checkedWrite({ ...session, checks: [] }, 1), undefined);
  assert.equal(checkedWrite({ ...session, checks: [item, { ...item, case: 11 }] }, 1), undefined);
  for (const calls of [[write, { ...write, turn: 2 }], [{ ...write, disputed: true }], [{ ...write, operation: "shell" }]]) {
    assert.equal(checkedWrite({ ...session, snapshot: { calls } }, 1), undefined);
  }
});
