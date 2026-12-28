import type { Call } from "../connection/contracts";
import type { Observation } from "../events/describe";
import { Cell, Received, Status } from "../shared/Cells";

import { names } from "./operations";
function response(call: Call) {
  if (call.disputed) return "Disputed";
  return (
    {
      ok: "Returned",
      error: "Tool error",
      denied: "Denied",
      interrupted: "Interrupted",
    }[call.tool_response] ?? "Unknown"
  );
}

// Only canonical starts produce rows. Results can arrive on a later turn.
export function toolCalls(events: Observation[]) {
  const seen = new Set<Call>();
  return events.flatMap((row) => {
    const c = row.call;
    if (!c || row.e.kind !== "call.started" || seen.has(c)) return [];
    seen.add(c);
    const name = names[c.operation];
    const exit =
      c.exit != null
        ? "Exit " + c.exit
        : (c.operation === "shell" ||
              c.has_wait ||
              c.process === "last_seen_running") &&
            c.tool_response !== "denied"
          ? "Unknown"
          : "—";
    const effect =
      { passed: "Passed", failed: "Failed", wrong_target: "Wrong target" }[
        c.effect_check
      ] ??
      (c.operation === "write" && c.tool_response !== "denied"
        ? "Unknown"
        : "—");
    return [
      {
        ...row,
        type: name,
        action: name,
        result: response(c),
        exit: c.disputed ? "Disputed" : exit,
        effect: c.disputed ? "Disputed" : effect,
      },
    ];
  });
}
type ToolRow = ReturnType<typeof toolCalls>[number];
export function ToolCells({ row }: { row: ToolRow }) {
  const { call, entry, type, link, result, exit, effect } = row;
  return (
    <>
      <Cell
        name={type}
        sub={call?.agent ? link + " · Subagent " + call.agent : link}
      />
      <Received time={entry.received_ms} />
      <Status
        name={result}
        tone={
          result === "Returned"
            ? "muted"
            : result === "Tool error"
              ? "bad"
              : "warn"
        }
      />
      <span className={call?.exit && !call.disputed ? "bad" : "muted"}>
        {exit}
        {call?.exited_on_turn && !call.disputed && (
          <small>Turn {call.exited_on_turn}</small>
        )}
      </span>
      <span
        className={
          effect === "Passed"
            ? "good"
            : effect === "Failed" || effect === "Wrong target"
              ? "bad"
              : "muted"
        }
      >
        {effect}
        {call?.checked_on_turn && !call.disputed && (
          <small>Turn {call.checked_on_turn}</small>
        )}
      </span>
    </>
  );
}
