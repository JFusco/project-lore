import { ChevronRight } from "lucide-react";
import type { Call, Tone } from "../../connection/contracts";
import { callOutcome } from "../../session/operations";
import { Status } from "../../shared/Cells";
import type { Observation } from "../describe";

type Props = {
  call: Call;
  related: Observation[];
  linkStatus: "linked" | "missing" | "unsupported";
  inspect: (seq: number) => void;
};

// Present the journal's verdict. A link needs its own matching observation
// from this call, even when that observation arrived on a later turn.
export function CallEvidence({ call, related, inspect, linkStatus }: Props) {
  function row(
    label: string,
    value: string,
    tone: Tone,
    receipt?: Observation,
  ) {
    const source = receipt && !receipt.entry.conflicted ? receipt.e : null;
    const detail = (
      <>
        <span className="flex flex-1 flex-col gap-1">
          {label}
          {source && (
            <span className="text-xs font-normal text-bui-muted">
              Turn {source.turn} · #{source.seq}
            </span>
          )}
        </span>
        <Status name={value} tone={tone} />
      </>
    );
    return source ? (
      <button className="bui-drawer-row" onClick={() => inspect(source.seq)}>
        {detail}
        <ChevronRight size={16} aria-hidden />
      </button>
    ) : (
      <div className="bui-drawer-row">{detail}</div>
    );
  }

  const denied = call.tool_response === "denied";
  const returned = related.find(
    ({ e }) =>
      (denied && e.kind === "permission.denied") ||
      (e.kind === "call.returned" && e.result === call.tool_response),
  );
  const exited = related.find(
    ({ e }) =>
      e.kind === "process.exited" &&
      e.turn === call.exited_on_turn &&
      e.exit === call.exit,
  );
  const check = related.find(
    ({ e }) => e.kind === "check.finished" && e.turn === call.checked_on_turn,
  );
  const { result, exit, effect } = callOutcome(call);

  return (
    <section className="detail-group">
      <h3>Call evidence</h3>
      <div className="links">
        {row("Tool response", result, returned?.tone ?? "warn", returned)}
        {exit &&
          row(
            "Process exit",
            exit,
            call.exit == null ? "warn" : call.exit === 0 ? "muted" : "bad",
            exited,
          )}
        {effect && row("Effect check", effect, check?.tone ?? "warn", check)}
      </div>
      {linkStatus !== "linked" && (
        <p className="mt-2 text-xs leading-relaxed text-bui-muted">
          {call.operation === "unsupported"
            ? "Unsupported tool. Recovery cannot be evaluated."
            : denied
              ? "A denied call cannot establish a recovery."
              : linkStatus === "unsupported"
                ? "Recovery drafts require independently checked Claude Code writes."
                : "No independent file check is linked to this write. A tool response alone cannot establish a recovery."}
        </p>
      )}
      {call.process === "last_seen_running" && (
        <p className="mt-2 text-xs leading-relaxed text-bui-muted">
          The process was last seen running. No exit was recorded.
        </p>
      )}
    </section>
  );
}
