import { useMemo, useState } from "react";
import { ArrowLeft, ChevronRight } from "lucide-react";
import { ImportedHistory } from "../session/ImportedHistory";
import { MemoryGraph } from "../memory/MemoryGraph";
import { ReviewPage } from "../review/ReviewPage";
import type { CheckLink, Page } from "../connection/contracts";
import { sessions, title, client, type Session } from "../session/session";
import { SessionCells, SessionHeading } from "../session/SessionCells";
import { RepairEvidence } from "../session/RepairEvidence";
import { Exchange } from "../session/Exchange";
import { ToolCoverage } from "../session/ToolCoverage";
import { ToolCells, toolCalls } from "../session/ToolCalls";
import { EventCells } from "../events/EventCells";
import { matches } from "./search";
import { describe } from "../events/describe";
import { EventDrawer } from "../events/drawer/EventDrawer";
import { Controls, initial } from "./Filters";
import { ToolingHealth } from "../health/ToolingHealth";
import { Topbar, type Tab } from "./Topbar";

const labels = {
  sessions: ["Session", "Client", "Project", "Status", "Last received", ""],
  events: ["Received", "Client", "Project", "Event", "Result", ""],
  calls: [
    "Tool",
    "Started",
    "Tool response",
    "Process exit",
    "Effect check",
    "",
  ],
  trace: ["Received", "Type", "Event", "Turn / Call", "Result", ""],
};
const size = 8;
export function Browser({ data }: { data: Page }) {
  const [imported, setImported] = useState(false);
  const [tab, setTab] = useState<Tab>("Sessions");
  const [review, openReview] = useState<
    Pick<CheckLink, "group"> & { case?: number }
  >();
  const [returnTo, rememberDraft] = useState<number>();
  const [id, select] = useState<number>();
  const [target, inspect] = useState<{ id: number; seq: number }>();
  const [filters, change] = useState(initial);
  const [callsOnly, setCallsOnly] = useState(false);
  const [within, refine] = useState(initial);
  const list = useMemo(() => sessions(data.sessions), [data]);
  const events = useMemo(
    () =>
      list
        .flatMap((s) => s.entries.map((entry) => describe(s, entry)))
        .sort(
          (a, b) =>
            b.entry.received_ms - a.entry.received_ms ||
            b.s.id - a.s.id ||
            b.e.seq - a.e.seq,
        ),
    [list],
  );
  function show(s?: Session, group?: number) {
    rememberDraft(group);
    inspect(undefined);
    select(s?.id);
    setCallsOnly(false);
    refine(initial);
    requestAnimationFrame(() => document.querySelector("h1")?.focus());
  }
  function switchTab(t: Tab) {
    setImported(false);
    setTab(t);
    openReview(undefined);
    change(initial);
    show();
  }
  if (tab === "Health" || tab === "Review" || tab === "Memory graph")
    return (
      <>
        <Topbar tab={tab} demo={data.demo} onTab={switchTab} />
        {tab === "Memory graph" ? (
          <MemoryGraph demo={data.demo} sessions={list} onReview={(group, evidence) => {
            switchTab("Review");
            openReview({ group, case: evidence });
          }} onSession={(s) => {
            switchTab("Sessions");
            show(s);
          }} />
        ) : tab === "Health" ? (
          <ToolingHealth />
        ) : (
          <ReviewPage
            demo={data.demo}
            link={review}
            sessions={list}
            onSession={(session, group) => {
              switchTab("Sessions");
              show(session, group);
            }}
          />
        )}
      </>
    );
  if (imported && data.history)
    return (
      <>
        <Topbar tab="Sessions" demo={data.demo} onTab={switchTab} />
        <ImportedHistory
          history={data.history}
          onBack={() => setImported(false)}
          live={list.map((s) => s.id)}
          onSession={(id) => {
            setImported(false);
            show(list.find((s) => s.id === id));
          }}
        />
      </>
    );
  const selected = list.find((s) => s.id === id);
  const event =
    target &&
    events.find((r) => r.s.id === target.id && r.e.seq === target.seq);
  const view = selected
    ? callsOnly
      ? "calls"
      : "trace"
    : tab === "Sessions"
      ? "sessions"
      : "events";
  const heading = selected ? (callsOnly ? "Tool calls" : "Events") : tab;
  const timeline =
    selected?.entries.map((entry) => describe(selected, entry)) ?? [];
  const calls = toolCalls(timeline);
  const source: Array<
    Session | (typeof timeline)[number] | (typeof calls)[number]
  > = selected
    ? callsOnly
      ? calls
      : timeline
    : tab === "Sessions"
      ? list
      : events;
  const [f, set] = selected
    ? ([within, refine] as const)
    : ([filters, change] as const);
  const rows = source.filter((r) => matches(r, f));
  const pages = Math.ceil(rows.length / size),
    page = Math.max(0, Math.min(f.page, pages - 1)),
    start = page * size;
  return (
    <>
      <title>{(selected ? title(selected) : tab) + " · Lore"}</title>
      <Topbar
        tab={selected ? "Sessions" : tab}
        demo={data.demo}
        onTab={switchTab}
      />
      <main>
        {selected && (
          <div id="context">
            <button
              className="back"
              id="back"
              onClick={() => {
                if (returnTo) {
                  switchTab("Review");
                  openReview({ group: returnTo });
                } else show();
              }}
            >
              <ArrowLeft size={16} />
              Back to {returnTo ? "review" : tab.toLowerCase()}
            </button>
            <SessionHeading s={selected} />
          </div>
        )}
        {selected?.repair ? (
          <RepairEvidence repair={selected.repair} onReview={() => {
            switchTab("Review");
            openReview(selected.repair);
          }} />
        ) : (
          <>
        {selected && <Exchange key={selected.id} s={selected} />}
        {selected && callsOnly && (
          <ToolCoverage key={"coverage-" + selected.id} s={selected} />
        )}
        <div className="tools">
          {selected ? (
            <div
              className="session-views"
              role="group"
              aria-label="Session details"
            >
              {[false, true].map((only) => (
                <button
                  key={String(only)}
                  aria-pressed={only === callsOnly}
                  onClick={() => {
                    if (only === callsOnly) return;
                    setCallsOnly(only);
                    refine(initial);
                  }}
                >
                  {only ? "Tool calls" : "Events"}{" "}
                  <span>{only ? calls.length : timeline.length}</span>
                </button>
              ))}
            </div>
          ) : (
            <h1 tabIndex={-1}>
              {heading}
              <span id="count">{rows.length}</span>
              {view === "sessions" && data.history && (
                <button className="seed-action" onClick={() => setImported(true)}>
                  Imported · {data.history.records.length}
                  {data.history.batches.some((b) => b.state !== "complete")
                    ? " · Preview"
                    : data.history.records.length ? "" : " · Seed history"}
                </button>
              )}
            </h1>
          )}
          <Controls
            filters={f}
            clients={list.map(client)}
            options={source.map((r) => ("s" in r ? r.type : r.status))}
            subject={heading}
            trace={!!selected}
            change={set}
          />
        </div>
        <div id="list">
          {rows.length ? (
            <>
              <div className={"row labels " + view}>
                {labels[view].map((x) => (
                  <span key={x}>{x}</span>
                ))}
              </div>
              {rows.slice(start, start + size).map((r) => (
                <button
                  className={"row " + view}
                  key={"s" in r ? r.s.id + "-" + r.e.seq : r.id}
                  onClick={() =>
                    "s" in r ? inspect({ id: r.s.id, seq: r.e.seq }) : show(r)
                  }
                >
                  {"exit" in r ? (
                    <ToolCells row={r} />
                  ) : "s" in r ? (
                    <EventCells row={r} trace={!!selected} />
                  ) : (
                    <SessionCells s={r} />
                  )}
                  <span className="arrow">
                    <ChevronRight size={16} />
                  </span>
                </button>
              ))}
            </>
          ) : (
            <div className="blank">
              {selected?.attempt?.desktop ? (
                <>
                  <h2>Manual check only</h2>
                  <p>This exercise cannot collect native events or tool calls.</p>
                </>
              ) : source.length ? (
                <>
                  <h2>No matching {heading.toLowerCase()}</h2>
                  <button onClick={() => set(initial)}>Clear filters</button>
                </>
              ) : (
                <>
                  <h2>No {heading.toLowerCase()} yet</h2>
                  <p>
                    {selected
                      ? callsOnly
                        ? "No call starts were observed in this session."
                        : "Waiting for the first observation."
                      : "Use lore watch --stdin in this approved checkout to capture a session."}
                  </p>
                </>
              )}
            </div>
          )}
        </div>
        <footer>
          <span role="status">
            {rows.length
              ? start +
                1 +
                "–" +
                Math.min(start + size, rows.length) +
                " of " +
                rows.length
              : ""}
            {data.more && !selected ? " · Recent sessions only" : ""}
          </span>
          {pages > 1 && (
            <div id="paging">
              <button
                id="prev"
                disabled={!page}
                onClick={() => set({ ...f, page: page - 1 })}
              >
                Previous
              </button>
              <span>
                {page + 1} / {pages}
              </span>
              <button
                id="next"
                disabled={page + 1 >= pages}
                onClick={() => set({ ...f, page: page + 1 })}
              >
                Next
              </button>
            </div>
          )}
        </footer>
          </>
        )}
      </main>
      {event && (
        <EventDrawer
          row={event}
          onReview={(link) => {
            switchTab("Review");
            openReview(link);
          }}
          onClose={() => inspect(undefined)}
          onSession={selected ? undefined : () => show(event.s)}
        />
      )}
    </>
  );
}
