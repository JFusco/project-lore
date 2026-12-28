import { CallValues } from "./CallValues";
import { ChevronRight } from "lucide-react";
import type { ReactNode } from "react";
import { Agent, Status, Project, clock } from "../../shared/Cells";
import { title } from "../../session/session";
import type { Observation } from "../describe";
import type { Section } from "./navigation";

const help: Record<string, string> = {
  "turn.interrupted":
    "A stopped turn can leave work running. Check for a later result before retrying.",
  "stream.error":
    "The input stream failed. The tool outcome is still unknown without a separate result.",
  "permission.denied": "The client reported a permission denial for this call.",
  "stream.lost": "The connection ended. A process may still finish.",
  "check.finished":
    "The check describes the target. The process can have a different outcome.",
};
export function LinkRow({
  label,
  detail,
  open,
}: {
  label: string;
  detail: ReactNode;
  open: () => void;
}) {
  return (
    <button className="bui-drawer-row" onClick={open}>
      <span className="flex-1">{label}</span>
      <span className="text-xs text-bui-muted">{detail}</span>
      <ChevronRight size={16} aria-hidden />
    </button>
  );
}
export function Overview({
  row,
  related,
  open,
  onSession,
}: {
  row: Observation;
  related: number;
  open: (to: Section) => void;
  onSession?: () => void;
}) {
  const { s, entry, e, action, result, tone, call } = row;
  const note =
    entry.conflicted || call?.disputed
      ? "Conflicting observations require review."
      : e.kind === "process.exited" &&
          e.exit !== 0 &&
          call?.effect_check === "passed"
        ? "The target passed its check even though the process exited with an error."
        : help[e.kind];
  return (
    <>
      <div className="flex items-center justify-between gap-3">
        <Agent s={s} />
        <Status name={result} tone={tone} />
      </div>
      <h2 className="mt-5 text-[22px]">{action}</h2>
      <div className="mt-1 text-bui-label text-bui-muted">
        {title(s)} · #{e.seq}
      </div>
      {note && (
        <p className="my-4 rounded-bui-control bg-bui-selected px-4 py-3 text-bui-label leading-relaxed">
          {note}
        </p>
      )}
      <section className="detail-group">
        <h3>Context</h3>
        <dl className="facts">
          <dt>Project</dt>
          <dd>
            <Project s={s} compact />
          </dd>
          <dt>Received</dt>
          <dd>
            {clock(entry.received_ms)} · Turn {e.turn}
          </dd>
          {e.call && (
            <>
              <dt>Original call</dt>
              <dd>
                Turn {e.owner || e.turn} · Call {e.call}
              </dd>
            </>
          )}
          {call?.agent && (
            <>
              <dt>Scope</dt>
              <dd>Subagent {call.agent}</dd>
            </>
          )}
          {s.client === "claude-code" && call?.target && (
            <>
              <dt>Target</dt>
              <dd>Local alias {call.target}</dd>
            </>
          )}
          {call?.wait_for && (
            <>
              <dt>Waiting for</dt>
              <dd>Call {call.wait_for}</dd>
            </>
          )}
        </dl>
      </section>
      {call &&
        !call.disputed &&
        (call.tool_response !== "unknown" ||
          call.exit != null ||
          call.has_wait ||
          s.client === "claude-code" ||
          call.operation !== "read" ||
          call.effect_check !== "unknown") && (
          <section className="detail-group">
            <h3>Call outcome</h3>
            <dl className="facts">
              {call.tool_response === "unknown" &&
                s.client === "claude-code" && (
                  <>
                    <dt>Tool response</dt>
                    <dd>Unknown</dd>
                  </>
                )}
              {call.tool_response !== "unknown" && (
                <>
                  <dt>Tool response</dt>
                  <dd>
                    {call.tool_response === "ok"
                      ? "Returned"
                      : call.tool_response}
                  </dd>
                </>
              )}
              {call.exit != null ? (
                <>
                  <dt>Process exit</dt>
                  <dd className={call.exit === 0 ? "muted" : "bad"}>
                    Exit {call.exit} · Turn {call.exited_on_turn}
                  </dd>
                </>
              ) : (
                (call.has_wait ||
                  call.process === "last_seen_running" ||
                  call.operation === "shell") &&
                call.tool_response !== "denied" && (
                  <>
                    <dt>Process exit</dt>
                    <dd className="warn">Unknown</dd>
                  </>
                )
              )}
              {(call.effect_check !== "unknown" ||
                (call.operation === "write" &&
                  call.tool_response !== "denied")) && (
                <>
                  <dt>Effect check</dt>
                  <dd>
                    {call.effect_check === "passed" ? (
                      <Status name="Passed" tone="good" />
                    ) : (
                      call.effect_check.replaceAll("_", " ")
                    )}
                  </dd>
                </>
              )}
            </dl>
          </section>
        )}
      <CallValues row={row} />
      <h3>Related activity</h3>
      <div className="links">
        {related > 1 && (
          <LinkRow
            label="Call history"
            detail={related + " events"}
            open={() => open({ kind: "history" })}
          />
        )}
        <LinkRow
          label="Event record"
          detail="Normalized"
          open={() => open({ kind: "record", seq: e.seq })}
        />
        {onSession && (
          <LinkRow label="View session" detail={s.display} open={onSession} />
        )}
      </div>
    </>
  );
}
