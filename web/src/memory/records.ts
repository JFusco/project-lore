import { kind, outcome, status, type Detail } from "../review/review";
import { client } from "../session/session";
import type { toolCalls } from "../session/ToolCalls";
import { membership, visibleLesson, type Evidence } from "./evidence";

export type RecordNode = {
  id: string;
  role: "event" | "tool" | "change" | "check" | "response" | "review" | "memory";
  label: string;
  note: string;
  title: string;
  description: string;
  fields: [string, string][];
  held?: boolean;
  open?: { label: string; go: () => void };
};

export type Lane = { nodes: RecordNode[]; joinsReview?: boolean };

export function caseLane(d: Detail, item: Evidence): Lane {
  const producer = item.client ?? d.client;
  const who = producer === "supervised" ? "Supervised" : client({ client: producer });
  const { support, source, joinsReview } = membership(d, item);
  const layout = item.check === "json-layout-v1";
  const baseline = d.kind === "recovery" && d.client === "supervised";
  const check = layout ? "JSON layout" : item.check === "exact-v1" ? "Exact file" : "File check";
  const ref = String(item.id);
  const nodes: RecordNode[] = [{
    id: ref + "-source", role: "event", label: baseline ? "Failed check" : kind[d.kind],
    note: who, title: baseline ? check + " failed" : kind[d.kind] + " recorded",
    description: baseline ? "The original file failed the check before this repair. The later result is recorded separately." : d.reason,
    fields: [["Client", who], ["Session", "S-" + item.session], ["Case", ref]],
  }];
  if (item.call) {
    nodes.push({
      id: ref + "-tool", role: "tool", label: "Write", note: "Call " + item.call,
      title: "Recorded write",
      description: "This case references a write in the source session. The reference alone cannot establish what changed.",
      fields: [["Client", who], ["Session", "S-" + item.session], ["Call", String(item.call)]],
    });
  } else if (baseline) {
    const changed = ["verified_recovery", "failure_persisted"].includes(item.outcome);
    nodes.push({
      id: ref + "-change", role: "change", label: changed ? "File changed" : item.outcome === "unchanged" ? "Unchanged" : "Unconfirmed",
      note: check, held: !changed, title: changed ? "File change observed" : "No confirmed change",
      description: "The repair summary compares file states. It does not identify a tool call or establish who edited the file.",
      fields: [["Client", who], ["Check", check], ["Tool call", "No link"]],
    });
  }
  if (d.kind === "recovery") {
    const missing = item.outcome === "baseline_failed";
    const result = outcome(item.outcome).name;
    const uncounted = (item.outcome === "verified_recovery" || item.outcome === "failure_persisted") &&
      !d.support?.includes(item.id) && !d.persistent_failures?.includes(item.id);
    const note = source === "Application only" ? source : support ? "Independent"
      : uncounted ? (item.origin && item.origin !== "independent" ? "Not independent" : "Overlapping")
      : "No support";
    const label = missing ? "No result" : item.outcome === "verified_recovery" ? "Verified"
      : item.outcome === "failure_persisted" ? "Still failing" : result;
    nodes.push({
      id: ref + "-check", role: "check", label,
      note,
      held: item.outcome !== "verified_recovery",
      title: missing ? "Waiting for a result" : result,
      description: missing ? "Only the failing baseline was recorded. Without another check, this repair cannot count."
        : support ? "This recovery counts toward the current draft. Version membership shows whether the reviewer saw this case."
        : "This case does not count as independent support for the current draft.",
      fields: [["Case", ref], ["Outcome", result], ["Evidence", source], ["Origin", item.origin ?? who]],
    });
  } else {
    nodes[0].fields.push(["Evidence", source]);
  }
  return { nodes, joinsReview };
}

export function memoryEnd(d: Detail): RecordNode[] {
  const v = d.latest;
  const advice = visibleLesson(d);
  const state = status(d.state).name;
  const unavailable = v?.state === "approved" && !advice;
  const version = v ? status(v.state).name + " v" + v.revision : undefined;
  const decided = v?.state === "approved" || v?.state === "rejected";
  const held = !advice && d.state !== "pending";
  const layout = d.cases.every((item) => item.check === "json-layout-v1");
  return [{
    id: "review", role: "review", label: v ? "Human review" : held ? "Review held" : "Review",
    note: version ?? state, held,
    title: v ? "Version " + v.revision + " review" : held ? "Review on hold" : "Awaiting review",
    description: d.objection || d.reason,
    fields: [["Current state", state], [decided ? "Decision" : "Version status", version ?? "Unpublished"],
      [d.kind === "recovery" ? "Current support" : "Cases", String(d.kind === "recovery" ? d.support?.length ?? 0 : d.cases.length)],
      ["Reviewed cases", String(d.reviewed?.length ?? 0)]],
  }, {
    id: "memory", role: "memory", label: layout ? "JSON layout" : advice ? "Lesson" : "Proposal",
    note: advice ? "Lesson v" + v?.revision : unavailable ? "Unavailable" : v ? status(v.state).name : "Unpublished",
    held: !advice,
    title: d.summary,
    description: advice ?? v?.reason ?? (v ? "This version is unavailable for recall." : "No approved version is available. This proposal stays out of recall."),
    fields: [["Evidence type", kind[d.kind]], ["Governing domain", "Unassigned"],
      ["Memory type", advice ? "Lesson" : v ? "Review record" : "Draft"], ["Status", unavailable ? "Unavailable" : state]],
  }];
}

type ToolRow = ReturnType<typeof toolCalls>[number];
export function toolLane(row: ToolRow): Lane {
  const { s, e, result, entry, type, link, exit, effect } = row;
  const disputed = entry.conflicted || row.call?.disputed;
  const response = disputed ? "Disputed" : result;
  const fields: RecordNode["fields"] = [["Response", response], ["Process exit", disputed ? "Disputed" : exit], ["Effect check", disputed ? "Disputed" : effect]];
  return { nodes: [{
    id: link + "-start", role: "event", label: "Tool started", note: client(s),
    held: disputed, title: "Start observation",
    description: "The session reported the start of a tool call. A result can arrive on a later turn.",
    fields: [["Session", s.display], ["Turn", String(e.turn)], ["Sequence", String(e.seq)]],
  }, {
    id: link + "-tool", role: "tool", label: type, note: link, title: type + " call",
    held: disputed, description: "The original turn and call identify this tool within the session.", fields,
  }, {
    id: link + "-result", role: "response", label: response, note: "Tool response",
    held: response !== "Returned", title: "Tool response",
    description: "A response does not prove process exit, a file change or lesson support. A dash indicates a field that does not apply.", fields,
  }] };
}
