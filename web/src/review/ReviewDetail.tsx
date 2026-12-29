import { ApplicationTrail } from "../shared/Application";
import type { Session } from "../session/session";
import { Producers } from "./Producers";
import { client } from "../session/session";
import { Status } from "../shared/Cells";
import { kind, outcome, status, type Detail } from "./review";
import { DecisionDialog } from "./DecisionDialog";

type Props = {
  draft: Detail;
  demo: boolean;
  sessions: Session[];
  onSession: (s: Session, group: number) => void;
  highlight?: number;
  refresh: (note: string) => void;
};

function highlightCase(row: HTMLDivElement | null) {
  row?.scrollIntoView({ block: "nearest" });
}

function explanation(d: Detail) {
  if (d.state === "blocked")
    return d.objection || "A supporting case was disputed. Review is blocked.";
  if (d.state === "collecting")
    return "Two independent recoveries are required before approval.";
  if (d.kind !== "recovery")
    return (
      "An explicit " +
      kind[d.kind].toLowerCase() +
      " can be reviewed without a file check."
    );
  if (d.client === "supervised")
    return "Each contributing case needs a separate task, failing base and change.";
  return "Only recoveries from independent tasks and revision pairs count.";
}

export function ReviewDetail({
  draft: d,
  demo,
  sessions,
  onSession,
  highlight,
  refresh,
}: Props) {
  const { latest } = d;
  return (
    <>
      <div className="flex flex-wrap items-center gap-3 text-bui-label">
        <Producers draft={d} />
        <span className="text-bui-muted">
          {kind[d.kind]}
          {!demo && " · This checkout"}
        </span>
        <span className="ml-auto">
          <Status {...status(d.state)} />
        </span>
      </div>
      <h2 className="mt-5 text-[22px]">{d.summary}</h2>
      <p className="mt-2 leading-relaxed text-bui-muted">{d.reason}</p>
      {d.suggestion && !latest && (
        <section className="mt-5 rounded-bui-control bg-(--soft) p-4">
          <h3 className="text-sm font-semibold">Suggested advice</h3>
          <p className="mt-2 leading-relaxed">{d.suggestion}</p>
          <p className="mt-2 text-xs text-bui-muted">
            Edit before approval. Only approved advice is available for recall.
          </p>
        </section>
      )}
      {latest && (
        <section className="mt-5 rounded-bui-control bg-(--soft) p-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="text-sm font-semibold">Version {latest.revision}</h3>
            {latest.state === "approved" && !latest.advice ? (
              <Status name="Unavailable" tone="warn" />
            ) : (
              <Status {...status(latest.state)} />
            )}
          </div>
          <p className="mt-2">
            {latest.advice ??
              latest.reason ??
              "This version is unavailable for recall."}
          </p>
          <p className="mt-2 text-xs text-bui-muted">Lesson {latest.id}</p>
        </section>
      )}
      <section className="mt-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h3 className="text-sm font-semibold">Evidence</h3>
          {d.kind === "recovery" && (
            <span className="text-bui-label text-bui-muted">
              {d.support.length} independent{" "}
              {d.support.length === 1 ? "recovery" : "recoveries"}
            </span>
          )}
        </div>
        <p
          className={
            "mt-1 text-bui-label " +
            (d.state === "blocked" ? "warn" : "text-bui-muted")
          }
        >
          {explanation(d)}
        </p>
        <div className="mt-3 max-h-80 overflow-y-auto rounded-bui-control border border-(--line)">
          {d.cases.map((c) => {
            const session = sessions.find(
              (s) => s.id === c.session && s.client === (c.client ?? d.client),
            );
            const independent =
              d.support?.includes(c.id) ||
              d.persistent_failures?.includes(c.id);
            const counted =
              c.outcome === "verified_recovery" ||
              c.outcome === "failure_persisted";
            return (
              <div
                key={c.id}
                ref={highlight === c.id ? highlightCase : undefined}
                className={
                  "flex flex-wrap items-center justify-between gap-2 border-b border-(--line) px-4 py-3 text-bui-label last:border-b-0 " +
                  (highlight === c.id ? "bg-bui-selected" : "")
                }
              >
                <div className="min-w-0">
                  {c.client && (
                    <div className="mb-1 text-xs text-bui-muted">
                      {client({ client: c.client })} · {c.check}
                      {c.origin !== "independent" && " · " + c.origin}
                    </div>
                  )}
                  {c.application && <ApplicationTrail item={c.application} />}
                  {session ? (
                    <button
                      className="font-medium text-bui-action-focus hover:underline"
                      onClick={() => onSession(session, d.id)}
                    >
                      Session {session.display}
                    </button>
                  ) : (
                    <span className="font-medium">Session S-{c.session}</span>
                  )}
                  {c.call && <span> · Call {c.call}</span>}
                  <div className="mt-1 text-xs text-bui-muted">
                    Case {c.id}
                    {counted && !independent && (c.origin && c.origin !== "independent" ? " · Not independent" : " · Overlapping evidence")}
                    {latest && (c.origin === "exposed"
                      ? " · Application only"
                      : d.reviewed.includes(c.id)
                        ? " · In version " + latest.revision
                        : " · Added since review")}
                  </div>
                </div>
                <Status {...outcome(c.outcome)} />
              </div>
            );
          })}
        </div>
      </section>
      {demo ? (
        <p className="mt-5 text-bui-label text-bui-muted">
          Demo only. Decisions are disabled.
        </p>
      ) : (
        <DecisionDialog draft={d} refresh={refresh} />
      )}
    </>
  );
}
