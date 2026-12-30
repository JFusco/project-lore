import { useLayoutEffect, useRef, useState } from "react";
import { Activity, ArrowRight, BookOpen, Clock3, FileDiff, Reply, ShieldCheck, SquareTerminal, UserCheck } from "lucide-react";
import type { Lane, RecordNode } from "./records";

const icons = { event: Activity, tool: SquareTerminal, change: FileDiff, check: ShieldCheck, response: Reply, review: UserCheck, memory: BookOpen };
const labels = { event: "Event", tool: "Tool call", change: "File state", check: "Result", response: "Response", review: "Review", memory: "Memory" };
type Point = { node: RecordNode; x: number; y: number; row: number };
type Edge = { a: Point; b: Point; held: boolean };

function layout(width: number, height: number, lanes: Lane[], end: RecordNode[]) {
  const narrow = width <= 605;
  const points: Point[] = [];
  const edges: Edge[] = [];
  const link = (a: Point, b: Point, blocked = false) =>
    edges.push({ a, b, held: !!(blocked || a.node.held || (b.node.held && b.node.role !== "review")) });
  const tail = end.map((node, i) => ({
    node, row: -1, x: width * (narrow ? [0.26, 0.735] : [0.68, 0.89])[i],
    y: height * (narrow ? 0.77 : 0.45),
  }));
  lanes.forEach(({ nodes, joinsReview }, row) => {
    const slots = nodes.map((node, i) => {
      const col = nodes.length === 1 ? 1 : i;
      const center = lanes.length === 1;
      const x = narrow
        ? center ? 0.36 : (row ? 0.59 : 0.115) + (col === 1 ? (row ? 0.007 : -0.007) : 0)
        : (end.length ? [0.105, 0.29, 0.48] : [0.15, 0.5, 0.85])[col];
      const y = narrow
        ? (end.length ? [0.105, 0.305, 0.505] : [0.15, 0.5, 0.85])[col]
        : center ? 0.44 : (row ? [0.66, 0.72, 0.64] : [0.24, 0.18, 0.26])[col];
      return { node, x: width * x, y: height * y, row };
    });
    points.push(...slots);
    for (let i = 1; i < slots.length; i++) link(slots[i - 1], slots[i]);
    if (tail.length) link(slots[slots.length - 1], tail[0], !joinsReview);
  });
  if (tail.length) link(tail[0], tail[1]);
  return { points: [...points, ...tail], edges, narrow };
}

function curve(a: Point, b: Point, vertical: boolean) {
  const dx = vertical ? 0 : (b.x - a.x) * 0.48;
  const dy = vertical ? (b.y - a.y) * 0.52 : 0;
  return ["M", a.x, a.y, "C", a.x + dx, a.y + dy, b.x - dx, b.y - dy, b.x, b.y].join(" ");
}

function Icon({ node }: { node: RecordNode }) {
  const Glyph = node.held && (node.role === "check" || node.role === "response") ? Clock3 : icons[node.role];
  return <Glyph size={node.role === "memory" ? 25 : 20} aria-hidden />;
}

export function Flow({ lanes, end = [], playing, selection }: {
  lanes: Lane[];
  end?: RecordNode[];
  playing: boolean;
  selection?: { id?: string; select: (id: string, row: number) => void };
}) {
  const board = useRef<HTMLDivElement>(null);
  const svg = useRef<SVGSVGElement>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const focusHeading = useRef(false);
  const [[w, h], resize] = useState([0, 0]);
  const { points, edges, narrow } = layout(w, h, lanes, end);
  const fallback = points[points.length - 1];
  const [localId, setLocalId] = useState(fallback.node.id);
  const selected = selection ? selection.id : localId;
  const current = points.find((p) => p.node.id === selected) ?? fallback;
  const { node } = current;
  if (!selection && localId !== node.id) setLocalId(node.id);

  function select(point: Point) {
    if (selection) selection.select(point.node.id, point.row);
    else setLocalId(point.node.id);
  }
  useLayoutEffect(() => {
    const observer = new ResizeObserver(([entry]) => resize([entry.contentRect.width, entry.contentRect.height]));
    observer.observe(board.current!);
    return () => observer.disconnect();
  }, []);
  useLayoutEffect(() => {
    if (playing) svg.current?.unpauseAnimations();
    else svg.current?.pauseAnimations();
  }, [playing]);
  useLayoutEffect(() => {
    if (focusHeading.current) {
      focusHeading.current = false;
      heading.current?.focus();
    }
  }, [node.id]);

  const active = (p: Point) => current.row < 0 || p.row < 0 || p.row === current.row;
  const nearby = edges.flatMap(({ a, b, held }) => {
    const point = a === current ? b : b === current ? a : undefined;
    return point ? [{ point, held }] : [];
  });
  const roles = [...new Set(points.map((p) => p.node.role))];
  return (
    <div className="mg-body">
      <section className="mg-stage" aria-label="Connected evidence">
        <div className="mg-board" ref={board}>
          <svg className="mg-paths" width="100%" height="100%" ref={svg} aria-hidden>
            {w > 0 && edges.map(({ a, b, held }, i) => {
              const path = curve(a, b, narrow && a.row !== -1);
              const visible = active(a) && active(b);
              return (
                <g key={a.node.id + path} data-role={a.node.role} data-held={held} opacity={visible ? 1 : 0.2}>
                  <path d={path} fill="none" stroke="currentColor" strokeWidth="7" opacity="0.065" />
                  <path d={path} fill="none" stroke="currentColor" strokeWidth="1.6" opacity="0.72" strokeDasharray={held ? "4 6" : undefined} />
                  {!held && visible && (
                    <g fill="currentColor">
                      <circle r="8" opacity=".18" />
                      <circle r="3.6" />
                      <animateMotion path={path} dur="2.6s" begin={(-i * 0.82 - 0.4) + "s"} repeatCount="indefinite" />
                    </g>
                  )}
                </g>
              );
            })}
          </svg>
          {w > 0 && points.map((p) => (
            <button type="button" key={p.node.id} className="mg-node" data-role={p.node.role} data-held={!!p.node.held}
              data-dim={!active(p)} style={{ left: p.x, top: p.y }} aria-pressed={p === current}
              aria-label={[labels[p.node.role], p.node.label, p.node.note, p.row >= 0 ? "Path " + (p.row + 1) : ""].join(" ")}
              onClick={() => select(p)}>
              <span className="mg-symbol"><Icon node={p.node} /></span>
              <span className="mg-caption">{p.node.label}<small>{p.node.note}</small></span>
            </button>
          ))}
        </div>
        <div className="mg-legend">
          {roles.filter((r) => r !== "review").map((r) => <span key={r} data-role={r}><i />{labels[r]}</span>)}
          {edges.some((e) => e.held) && <span data-held="true"><b />Held</span>}
        </div>
      </section>
      <section className="mg-inspector" aria-label="Selected record" aria-live="polite" aria-atomic="true">
        <div>
          <div className="mg-kind" data-role={node.role} data-held={!!node.held}>
            <Icon node={node} />{labels[node.role]}
          </div>
          <h2 ref={heading} tabIndex={-1}>{node.title}</h2>
          <p>{node.description}</p>
        </div>
        <dl>{node.fields.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl>
        <div className="mg-links">
          <span>Connected records</span>
          {node.open && <button onClick={node.open.go}>{node.open.label}<ArrowRight size={14} aria-hidden /></button>}
          {nearby.map(({ point, held }) => (
            <button key={point.node.id} type="button" onClick={() => {
              focusHeading.current = true;
              select(point);
            }}>
              {point.node.label}{nearby.filter((p) => p.point.node.label === point.node.label).length > 1 && " · " + (point.row + 1)}
              {held && " · Held connection"}
              <ArrowRight size={14} aria-hidden />
            </button>
          ))}
        </div>
      </section>
    </div>
  );
}
