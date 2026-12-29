import { useState } from "react";
import { ArrowLeft, ChevronRight, Search } from "lucide-react";
import type { SeedBatch, SeedHistory } from "../connection/contracts";
import { Message } from "./ModelExchanges";

const sources = ["codex-cli", "claude-code", "review-plan", "review-implementation", "other-cli"];
const label = (source: string) =>
  source === "codex-cli" ? "Codex CLI" :
  source === "claude-code" ? "Claude Code" :
  source === "other-cli" ? "Other CLI" : source;

function Instructions() {
  const [source, setSource] = useState(sources[0]);
  const [days, setDays] = useState("30");
  const [text, setText] = useState(false);
  const review = source.startsWith("review-");
  return (
    <details className="seed-guide">
      <summary>Seed history from this checkout</summary>
      <p>Run lore seed scope at the project root. Verify the original checkout and revision keys with the exporter. Only select a trusted private {review ? "review run" : "export"}. Desktop history is unsupported.</p>
      <div className="flex flex-wrap items-center gap-4">
        <select aria-label="Source" className="bui-select" value={source} onChange={e => setSource(e.target.value)}>
          {sources.map(s => <option value={s} key={s}>{label(s)}</option>)}
        </select>
        <select aria-label="Window" className="bui-select" value={days} onChange={e => setDays(e.target.value)}>
          {["1","7","14","30"].map(n => <option value={n} key={n}>Last {n} {n === "1" ? "day" : "days"}</option>)}
        </select>
        <label><input type="checkbox" disabled={review} checked={review || text} onChange={e => setText(e.target.checked)} /> Include filtered conversation text</label>
      </div>
      <p>Review and authorize in the operator terminal. Replace the three placeholders before running.</p>
      <code>lore seed preview --authorize --checkout CHECKOUT --revision REVISION --source {source} --file PATH --days {days}{review || text ? " --content" : ""}</code>
    </details>
  );
}

function Batch({ b }: { b: SeedBatch }) {
  const done = b.state === "complete";
  return (
    <article className="seed-batch">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="mr-auto font-semibold">{label(b.source)}</h3>
        <span className="seed-badge">{done ? "Imported" : b.state === "preview" ? "Preview" : "Paused"}</span>
      </div>
      <p>{b.days} {b.days === 1 ? "day" : "days"} through {new Date(b.until).toLocaleDateString()} · {b.content ? "Metadata and filtered text" : "Metadata only"}</p>
      <p><strong>{b.eligible} eligible</strong> · {b.excluded} excluded · {b.unsupported} unsupported · {b.oversized} oversized</p>
      <p>About {b.bytes.toLocaleString()} bytes · {b.cursor} processed · {b.added} added</p>
      <details>
        <summary>{done ? "Batch and removal" : "Review selection and commands"}</summary>
        <p>Checkout {b.checkout.slice(0,12)} · Revision {b.revision.slice(0,12)} · Batch {b.id}</p>
        {!done && b.eligible > 0 && (
          <>
            <p>Confirm with the original path. Add --limit 1 to pause after one record.</p>
            <code>lore seed import --batch {b.id} --file PATH --confirm</code>
          </>
        )}
        <p>{b.state === "preview" ? "Cancel this preview" : "Forget this batch and its progress"}</p>
        <code>lore seed forget --batch {b.id} --confirm</code>
      </details>
    </article>
  );
}

export function ImportedHistory({ history, onBack, live, onSession }: {
  history: SeedHistory;
  onBack: () => void;
  live: number[];
  onSession: (id: number) => void;
}) {
  const [query, search] = useState("");
  const [id, show] = useState<number>();
  const [source, filter] = useState("");
  const current = history.records.find(r => r.id === id);
  const batchSources = new Map(history.batches.map(b => [b.id, b.source]));
  const term = query.trim().toLowerCase();
  const records = history.records.filter(item =>
    [item, ...(item.copies ?? [])].some(r =>
      (!source || batchSources.get(r.batch) === source) &&
      ["Imported", r.workflow, r.stage, r.role, label(r.client), r.parent, r.batch,
        r.request.value?.text, r.reply.value?.text, r.request.model, r.reply.model,
        r.disputed ? "Conflict" : ""].join(" ").toLowerCase().includes(term))
  ).sort((a,b) => b.at - a.at || b.turn - a.turn);
  const pending = history.batches.filter(b => b.state !== "complete");
  const complete = history.batches.filter(b => b.state === "complete");
  function liveLink(session?: number) {
    if (session === undefined) return null;
    return <p>Linked live session {session} {live.includes(session) &&
      <button className="seed-action" onClick={() => onSession(session)}>Open session</button>}</p>;
  }
  return (
    <main className="seed">
      <title>Imported sessions · Lore</title>
      <button className="back" onClick={() => current ? show(undefined) : onBack()}>
        <ArrowLeft size={16} /> Back to {current ? "imported history" : "sessions"}
      </button>
      <div className="tools">
        <h1>Imported {current ? "exchange" : "history"}{!current && <span id="count">{records.length}</span>}</h1>
        {!current && <div className="filters">
          <label className="search"><Search size={16} aria-hidden />
            <input type="search" aria-label="Search imported history" placeholder="Find a prompt or reply" autoComplete="off" value={query} onChange={e => search(e.target.value)} />
          </label>
          <select className="bui-select" aria-label="Filter history" value={source} onChange={e => filter(e.target.value)}>
            <option value="">All sources</option>
            {sources.map(s => <option value={s} key={s}>{label(s)}</option>)}
          </select>
        </div>}
      </div>
      <p className="seed-note">For human review only. Imported history cannot trigger work, verify a repair or teach Lore a lesson.</p>
      {current ? (
        <>
          <section className="exchange">
            <h2 className="mt-5 text-base">{current.workflow} · {label(current.client)}</h2>
            <p className="my-3 text-sm">{current.stage} · {current.role} · Turn {current.turn} · {new Date(current.at).toLocaleString()}</p>
            <p className="my-3 text-sm text-bui-muted">Parent {current.parent} · Batch {current.batch}</p>
            <p className="my-3 text-sm text-bui-muted wrap-anywhere">Revision {current.revision}</p>
            {current.disputed && <p role="status">Conflict · Review each version separately.</p>}
            {liveLink(current.live)}
            <Message historical request item={current.request} context="Imported exchange" />
            <Message historical item={current.reply} context="Imported exchange" />
          </section>
          {current.copies?.map(copy => (
            <details className="seed-guide" key={copy.id}>
              <summary>Another version · Batch {copy.batch}</summary>
              <p>{label(copy.client)} · {copy.workflow} · {copy.role} · {copy.stage} · Turn {copy.turn} · {new Date(copy.at).toLocaleString()}</p>
              <p className="text-bui-muted">Revision {copy.revision}</p>
              {liveLink(copy.live)}
              <Message historical request item={copy.request} context="Imported source" />
              <Message historical item={copy.reply} context="Imported source" />
            </details>
          ))}
          <button className="seed-action" onClick={() => { search(current.parent); filter(""); show(undefined); }}>See related exchanges</button>
        </>
      ) : (
        <>
          <Instructions />
          {pending.length > 0 && <section className="seed-grid" aria-label="Pending imports">
            {pending.map(b => <Batch key={b.id} b={b} />)}
          </section>}
          {records.length > 0 ? (
            <section className="seed-list" aria-label="Imported exchanges">
              {records.map(r =>
                <button key={r.id} onClick={() => show(r.id)}>
                  <span><strong>{label(r.client)}</strong><small>{r.workflow} · {r.role}{r.copies && " · " + (1 + r.copies.length) + " versions"}</small></span>
                  <span className="truncate">{r.request.value?.text || r.request.state}<small className="truncate">{r.reply.value?.text || r.reply.state}</small></span>
                  <span className="seed-badge">{r.disputed ? "Conflict" : r.live ? "Linked to live" : "Imported"}</span>
                  <span>Turn {r.turn}</span>
                  <ChevronRight size={16} aria-hidden />
                </button>
              )}
            </section>
          ) : <p className="my-6 text-sm text-bui-muted" role="status">{history.records.length ? "No matching exchanges." : "No exchanges imported yet."}</p>}
          {complete.length > 0 && <details className="seed-guide">
            <summary>Imported batches and removal · {complete.length}</summary>
            <div className="seed-grid">{complete.map(b => <Batch key={b.id} b={b} />)}</div>
          </details>}
        </>
      )}
    </main>
  );
}
