import type { Call } from "../connection/contracts";
import type { Observation } from "../events/describe";
import { Cell, Received, Status } from "../shared/Cells";

import { callOutcome, names } from "./operations";

// Only canonical starts produce rows. Results can arrive on a later turn.
export function toolCalls(events: Observation[]) {
  const seen = new Set<Call>();
  return events.flatMap((row) => {
    const c = row.call;
    if (!c || row.e.kind !== "call.started" || seen.has(c)) return [];
    seen.add(c);
    const name = names[c.operation];
    const { result, exit, effect } = callOutcome(c);
    return [
      {
        ...row,
        type: name,
        action: name,
        result,
        exit: exit ?? "—",
        effect: effect ?? "—",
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
