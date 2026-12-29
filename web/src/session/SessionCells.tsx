import { Cell, Agent, Project, Status, Received } from "../shared/Cells";
import { title, type Session } from "./session";
export function SessionCells({ s }: { s: Session }) {
  const n = s.entries.length;
  return (
    <>
      <Cell
        name={title(s)}
        sub={s.repair ? s.display + " · Supervised repair" :
          (s.title ? s.display + " · " : "") +
          (s.attempt ? "Task " + s.attempt.task.toString(36) + " · " : "") +
          (s.attempt?.desktop ? "Manual check" : n + (n === 1 ? " event" : " events")) +
          (s.snapshot.unresolved_calls > 0 &&
          s.snapshot.turns.at(-1)?.status === "open"
            ? " · Open turn"
            : "") +
          (s.snapshot.unresolved_calls > 0 && s.status !== "Unresolved"
            ? " · " + s.snapshot.unresolved_calls + " unresolved"
            : "")
        }
      />
      <Agent s={s} />
      <Project s={s} />
      <Status name={s.status} tone={s.tone} />
      <Received time={s.received_ms ?? s.entries.at(-1)?.received_ms} />
    </>
  );
}
export function SessionHeading({ s }: { s: Session }) {
  const n = s.snapshot.turns.length,
    m = s.snapshot.unresolved_calls;
  return (
    <>
      <div className="session-title">
        <h1 tabIndex={-1}>{title(s)}</h1>
        <Status name={s.status} tone={s.tone} />
      </div>
      <div className="meta">
        <Agent s={s} />
        <Project s={s} compact />
        {s.repair ? (
          <span>Supervised repair · {s.display}</span>
        ) : s.attempt?.desktop ? (
          <span>Manual check · Session {s.id}</span>
        ) : (
          <>
            <span>
              {s.display} · {n} {n === 1 ? "turn" : "turns"}
            </span>
            <span>
              {m} unresolved {m === 1 ? "call" : "calls"}
            </span>
          </>
        )}
      </div>
    </>
  );
}
