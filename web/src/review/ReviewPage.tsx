import { useRef, useState } from "react";
import { ChevronRight, Inbox } from "lucide-react";
import type { Session } from "../session/session";
import { Producers } from "./Producers";
import { Status } from "../shared/Cells";
import { status } from "./review";
import { useReview } from "./useReview";
import { ReviewDetail } from "./ReviewDetail";

type Props = {
  demo: boolean;
  link?: { group: number; case?: number };
  sessions: Session[];
  onSession: (s: Session, group: number) => void;
};
export function ReviewPage({ demo, link, sessions, onSession }: Props) {
  const { view, selection, select, reload } = useReview(demo, link?.group);
  const notice = useRef<HTMLParagraphElement>(null);
  const [message, announce] = useState("");
  function refresh(note: string) {
    announce(note);
    reload();
    requestAnimationFrame(() => notice.current?.focus());
  }
  const items = view?.items ?? [];
  const detail = view?.detail;
  const listed = items.some((item) => item.id === selection);
  const linkedCase = link && selection === link.group ? link.case : undefined;
  const pending = items.filter((d) => d.state === "pending");
  const others = items.filter((d) => d.state !== "pending");
  return (
    <>
      <title>Review · Lore</title>
      <main>
        <div className="tools">
          <h1 tabIndex={-1}>
            Review {view && <span id="count">{pending.length} pending</span>}
          </h1>
        </div>
        {message && (
          <p
            ref={notice}
            tabIndex={-1}
            role="status"
            className="mb-4 text-bui-label"
          >
            {message}
          </p>
        )}
        {view && link && selection === link.group && !listed && (
          <p role="alert" className="mb-4 text-bui-label">
            The linked draft is missing from this checkout. Review the original
            check before proceeding.
          </p>
        )}
        {linkedCase !== undefined &&
          detail &&
          detail.id === selection &&
          !detail.cases.some((c) => c.id === linkedCase) && (
            <p role="alert" className="mb-4 text-bui-label">
              The linked case is no longer available.
            </p>
          )}
        {!view ? (
          <div className="blank" role="status">
            {view === null
              ? "Review unavailable. Check project approval."
              : "Loading review…"}
          </div>
        ) : !items.length ? (
          <div className="blank">
            <Inbox className="mx-auto mb-3" size={26} />
            <h2>No drafts yet</h2>
            <p>
              Decisions, corrections and independent checks will appear here.
            </p>
          </div>
        ) : (
          <div className="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_minmax(0,1.75fr)]">
            <div className="max-h-72 overflow-y-auto rounded-xl border border-(--line) bg-bui-field md:max-h-[calc(100dvh-12rem)]">
              {[
                { heading: "Needs review", rows: pending },
                { heading: "Other drafts and lessons", rows: others },
              ].map(
                ({ heading, rows }) =>
                  rows.length > 0 && (
                    <section key={heading} aria-label={heading}>
                      <h2 className="bg-(--soft) px-5 py-3 text-bui-label font-medium tracking-normal text-bui-muted">
                        {heading}
                      </h2>
                      {rows.map((item) => (
                        <button
                          key={item.id}
                          aria-current={
                            selection === item.id ? "true" : undefined
                          }
                          onClick={() => {
                            announce("");
                            select(item.id);
                            requestAnimationFrame(() =>
                              document
                                .querySelector<HTMLElement>("#draft")
                                ?.focus(),
                            );
                          }}
                          className="block w-full border-t border-(--line) px-5 py-4 text-left wrap-anywhere hover:bg-(--soft) focus-visible:-outline-offset-2 aria-[current=true]:bg-bui-selected"
                        >
                          <span className="flex items-center justify-between gap-2">
                            <Producers draft={item} />
                            <Status {...status(item.state)} />
                          </span>
                          <span className="mt-2 flex items-center justify-between gap-3 font-medium">
                            <span>{item.summary}</span>
                            <ChevronRight size={16} aria-hidden />
                          </span>
                        </button>
                      ))}
                    </section>
                  ),
              )}
            </div>
            <div
              id="draft"
              tabIndex={-1}
              className="min-w-0 rounded-xl border border-(--line) bg-bui-field p-5 wrap-anywhere focus:outline-none sm:p-7"
            >
              {detail && detail.id === selection ? (
                <ReviewDetail
                  key={selection}
                  draft={detail}
                  demo={demo}
                  sessions={sessions}
                  onSession={onSession}
                  highlight={linkedCase}
                  refresh={refresh}
                />
              ) : (
                <p role="status">
                  {listed
                    ? "Loading evidence…"
                    : "This draft is no longer available. Choose another."}
                </p>
              )}
            </div>
          </div>
        )}
      </main>
    </>
  );
}
