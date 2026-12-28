import type { Session } from "../session/session";
import type { Entry, Tone } from "../connection/contracts";
import { names } from "../session/operations";
export type Observation = ReturnType<typeof describe>;
const kinds: Record<string, [string, string, string, Tone]> = {
  "turn.started": ["Turn", "Turn started", "Open", "info"],
  "turn.completed": ["Turn", "Turn completed", "Completed", "good"],
  "turn.interrupted": ["Turn", "Turn interrupted", "Interrupted", "warn"],
  "turn.failed": ["Turn", "Turn failed", "Failed", "bad"],
  "call.started": ["Tool", "Tool started", "Started", "info"],
  "call.returned": ["Tool", "Tool returned", "Returned", "muted"],
  "process.running": ["Process", "Process observed", "Running", "info"],
  "process.exited": ["Process", "Process exited", "Exit", "muted"],
  "wrapper.started": ["Wrapper", "Wrapper started", "Started", "info"],
  "wrapper.returned": ["Wrapper", "Wrapper returned", "Returned", "muted"],
  "check.finished": ["Check", "Effect checked", "Checked", "muted"],
  "hook.started": ["Hook", "Hook started", "Started", "info"],
  "hook.returned": ["Hook", "Hook returned", "Returned", "muted"],
  "permission.denied": ["Permission", "Permission denied", "Denied", "warn"],
  "stream.error": ["Stream", "Transport error", "Disconnected", "bad"],
  gap: ["Stream", "Missing observation", "Gap", "warn"],
  "stream.lost": ["Stream", "Connection lost", "Disconnected", "warn"],
};
const responses: Record<string, [string, Tone]> = {
  ok: ["Returned", "muted"],
  error: ["Tool error", "bad"],
  denied: ["Denied", "warn"],
  interrupted: ["Interrupted", "warn"],
  passed: ["Passed", "good"],
  failed: ["Failed", "bad"],
};
export function describe(s: Session, entry: Entry) {
  const e = entry.event;
  let [type, action, result, tone] = kinds[e.kind] ?? [
    "Other",
    e.kind,
    "Recorded",
    "muted",
  ];
  const call = e.call
    ? s.calls.get((e.owner || e.turn) + "/" + e.call)
    : undefined;
  const op = e.op || call?.operation;
  if (e.kind === "call.started" && op) action = names[op] + " started";
  if (e.kind === "call.returned" && op)
    action = (op === "shell" ? "Shell" : names[op]) + " returned";
  if (e.result && responses[e.result]) [result, tone] = responses[e.result];
  if (e.kind === "process.exited")
    [result, tone] = ["Exit " + e.exit, e.exit === 0 ? "good" : "bad"];
  if (e.kind === "check.finished" && call?.effect_check === "wrong_target")
    [result, tone] = ["Wrong target", "bad"];
  if (entry.conflicted || call?.disputed) [result, tone] = ["Disputed", "warn"];
  const link = "T" + (e.owner || e.turn) + (e.call ? "/C" + e.call : "");
  return { s, entry, e, type, action, result, tone, link, call };
}
