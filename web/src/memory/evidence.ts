import type { Detail } from "../review/review";

export type Evidence = Detail["cases"][number];

// The queue and the session list refresh independently. Never infer a
// reviewed source or a tool from recency, labels or position in a list.
export function membership(d: Detail, item: Evidence) {
  const application = item.origin === "exposed" || Boolean(item.application);
  const inVersion = !application && !!d.latest && !!d.reviewed?.includes(item.id);
  const support = !application && item.outcome === "verified_recovery" &&
    !!d.support?.includes(item.id);
  const submitted = d.kind !== "recovery" && item.outcome === "submitted";
  return {
    support,
    source: application ? "Application only"
      : !d.latest ? "Current draft"
      : inVersion ? "In version " + d.latest.revision : "Outside version",
    // A retained outcome is not necessarily support for this version.
    joinsReview: !application && (!d.latest || inVersion) &&
      (support || submitted) && d.state !== "blocked",
  };
}

export function visibleLesson(d: Detail) {
  const v = d.latest;
  return d.state === "approved" && v?.state === "approved" && v.advice
    ? v.advice : undefined;
}

// A call number can be reused on another turn. The check link carries no
// turn, so only offer the shortcut when the write is unambiguous.
export function checkedWrite(s: import("../session/session").Session, call: number) {
  if (s.client !== "claude-code") return;
  const matches = s.snapshot.calls.filter((c) => c.operation === "write" && c.call === call);
  if (matches.length !== 1 || matches[0].disputed) return;
  const links = s.checks?.filter((item) => item.call === call) ?? [];
  if (links.length === 1) return links[0];
}
