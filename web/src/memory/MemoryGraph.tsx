import { useEffect, useState } from "react";
import { ArrowUpRight, ChevronLeft, ChevronRight, Pause, Play } from "lucide-react";
import { useReview } from "../review/useReview";
import { describe } from "../events/describe";
import { client, title, type Session } from "../session/session";
import { toolCalls } from "../session/ToolCalls";
import { checkedWrite } from "./evidence";
import { Flow } from "./Flow";
import { caseLane, memoryEnd, toolLane } from "./records";

type Props = {
  demo: boolean;
  sessions: Session[];
  onReview: (group: number, evidence?: number) => void;
  onSession: (session: Session) => void;
};

function Pager({ page, count, change }: { page: number; count: number; change: (n: number) => void }) {
  if (count <= 2) return null;
  return (
    <div className="mg-pager">
      <button aria-label="Previous paths" disabled={!page} onClick={() => change(page - 1)}><ChevronLeft size={16} /></button>
      <span>{2 * page + 1}–{Math.min(count, 2 * page + 2)} of {count}</span>
      <button aria-label="Next paths" disabled={2 * page + 2 >= count} onClick={() => change(page + 1)}><ChevronRight size={16} /></button>
    </div>
  );
}

function Lessons({ demo, onReview, sessions, onSession, playing }: Props & { playing: boolean }) {
  const { view, select, selection } = useReview(demo, undefined, false);
  const [navigation, navigate] = useState<{ page: number; caseId?: number; nodeId?: string }>({ page: 0 });
  if (!view) return <p role="status" className="blank">{view === null ? "Review unavailable. Check project approval." : "Loading evidence…"}</p>;
  const available = view.items.some((item) => item.id === selection);
  if (!available && (navigation.nodeId !== undefined || navigation.page !== 0)) navigate({ page: 0 });
  if (!view.items.length) return <p className="blank">No drafts or lessons yet. Explore recent tool calls instead.</p>;
  const detail = view.detail?.id === selection ? view.detail : undefined;
  const count = detail?.cases?.length ?? 0;
  const caseIndex = detail?.cases?.findIndex((item) => item.id === navigation.caseId) ?? -1;
  const page = caseIndex >= 0 ? Math.floor(caseIndex / 2)
    : Math.min(navigation.page, Math.max(0, Math.ceil(count / 2) - 1));
  const lanes = detail?.cases?.slice(page * 2, page * 2 + 2).map((item) => {
    const lane = caseLane(detail, item);
    const source = sessions.find((s) => s.id === item.session && s.client === (item.client ?? detail.client));
    const link = source && item.call ? checkedWrite(source, item.call) : undefined;
    if (source && link?.group === detail.id && link.case === item.id) {
      const tool = lane.nodes.find((node) => node.role === "tool");
      if (tool) tool.open = { label: "Source session", go: () => onSession(source) };
    }
    return lane;
  });
  if (detail && navigation.caseId !== undefined) {
    const lane = caseIndex >= 0 ? lanes?.[caseIndex % 2] : undefined;
    if (!lane?.nodes.some((node) => node.id === navigation.nodeId)) navigate({ page });
    else if (navigation.page !== page) navigate({ ...navigation, page });
  }
  return (
    <>
      <div className="mg-picker">
        <select className="bui-select" aria-label="Draft or lesson" value={selection ?? ""} onChange={(e) => {
          navigate({ page: 0 });
          select(Number(e.target.value));
        }}>
          {!available && <option value={selection ?? ""} disabled>Unavailable</option>}
          {view.items.map((item) => <option key={item.id} value={item.id}>{item.summary}</option>)}
        </select>
        <Pager page={page} count={count} change={(page) => navigate({ page })} />
        {detail && <button className="mg-open" onClick={() => onReview(detail.id)}>Open review <ArrowUpRight size={15} /></button>}
      </div>
      {detail && lanes?.length ? (
        <Flow key={detail.id}
          lanes={lanes}
          end={memoryEnd(detail)} playing={playing}
          selection={{
            id: navigation.nodeId,
            select: (nodeId, row) => navigate({
              page, nodeId, caseId: row < 0 ? undefined : detail.cases[page * 2 + row].id,
            }),
          }} />
      ) : <p role="status" className="blank">{available && !detail ? "Loading evidence…" : "This evidence is no longer available."}</p>}
    </>
  );
}

function Tools({ sessions, onSession, onReview, playing }: Props & { playing: boolean }) {
  const choices = sessions.filter((s) => s.entries.some((e) => e.event.kind === "call.started"));
  const [id, select] = useState(choices[0]?.id);
  const [index, change] = useState(0);
  const session = choices.find((s) => s.id === id);
  const calls = session ? toolCalls(session.entries.map((entry) => describe(session, entry))) : [];
  const page = Math.min(index, Math.max(0, Math.ceil(calls.length / 2) - 1));
  const lanes = calls.slice(page * 2, page * 2 + 2).map((row) => {
    const lane = toolLane(row);
    const link = row.call?.operation === "write" && !row.entry.conflicted && checkedWrite(row.s, row.call.call);
    if (link) {
      for (const node of lane.nodes) {
        node.open = { label: "Linked review", go: () => onReview(link.group, link.case) };
      }
    }
    return lane;
  });
  if (!choices.length) return <p className="blank">No tool starts in recent sessions.</p>;
  return (
    <>
      <div className="mg-picker">
        <select className="bui-select" aria-label="Recent session" value={session?.id ?? ""} onChange={(e) => {
          change(0);
          select(Number(e.target.value));
        }}>
          {!session && <option value="" disabled>Select a session</option>}
          {choices.map((s) => <option key={s.id} value={s.id}>{title(s)} · {client(s)} · {s.display}</option>)}
        </select>
        <Pager page={page} count={calls.length} change={change} />
        {session && <button className="mg-open" onClick={() => onSession(session)}>Open session <ArrowUpRight size={15} /></button>}
      </div>
      {session && calls.length ? (
        <Flow key={session.id + "/" + page} lanes={lanes} playing={playing} />
      ) : <p role="status" className="blank">No matching tool calls available.</p>}
    </>
  );
}

const reduced = "(prefers-reduced-motion: reduce)";
export function MemoryGraph(props: Props) {
  const [playing, setPlaying] = useState(() => !matchMedia(reduced).matches);
  const [tools, showTools] = useState(false);
  useEffect(() => {
    const preference = matchMedia(reduced);
    function pause() { if (preference.matches) setPlaying(false); }
    preference.addEventListener("change", pause);
    return () => preference.removeEventListener("change", pause);
  }, []);
  const Toggle = playing ? Pause : Play;
  return (
    <main className="memory-graph">
      <title>Memory graph · Lore</title>
      <div className="tools">
        <h1 tabIndex={-1}>Memory graph</h1>
        <div className="mg-controls">
          <div className="mg-switch" role="group" aria-label="Graph view">
            <button aria-pressed={!tools} onClick={() => showTools(false)}>Lessons</button>
            <button aria-pressed={tools} onClick={() => showTools(true)}>Tool calls</button>
          </div>
          <button className="mg-play" aria-label={playing ? "Pause flow" : "Play flow"} onClick={() => setPlaying(!playing)}>
            <Toggle size={15} fill="currentColor" aria-hidden />{playing ? "Pause" : "Play"}
          </button>
        </div>
      </div>
      <div className="mg-panel">
        {tools ? <Tools {...props} playing={playing} /> : <Lessons {...props} playing={playing} />}
      </div>
    </main>
  );
}
