import type { ReactNode } from "react";
import type { Tone } from "../connection/contracts";
import {
  CircleCheck,
  CircleAlert,
  CircleX,
  Clock,
  CircleMinus,
  Folder,
} from "lucide-react";
import { client, icon, project, type Session } from "../session/session";
const marks = [
  <svg viewBox="0 0 32 32" aria-hidden="true">
    <rect width="32" height="32" fill="#294edb" />
    <path d="m5 23 9-17 3.1 5.9-6 11.1z" fill="#fff" />
    <path d="m14 23 6.4-12 6.5 12z" fill="#a4d5ff" />
  </svg>,
  <svg viewBox="0 0 32 32" aria-hidden="true">
    <rect width="32" height="32" fill="#f7c878" />
    <g fill="#613308">
      <path d="M15 26C8 25 5 20 6 12c7 0 10 5 9 14Zm2-3C16 12 19 7 27 7c0 9-3 14-10 16Z" />
      <circle cx="12" cy="8" r="3.3" />
    </g>
  </svg>,
  <svg viewBox="0 0 32 32" aria-hidden="true">
    <rect width="32" height="32" fill="#096b6c" />
    <g stroke="#c6f9e9" strokeLinecap="round" fill="none" strokeWidth="2.3">
      <path d="M6 12q5-6 10-2t10-2M6 18q5-6 10-2t10-2M6 24q5-6 10-2t10-2" />
    </g>
  </svg>,
];
export function Project({
  s,
  compact = false,
}: {
  s: Session;
  compact?: boolean;
}) {
  const [name, sub] = project(s);
  return (
    <span className="project">
      {marks[s.project ?? -1] || <Folder aria-hidden size={20} />}
      {compact ? name : <Cell name={name} sub={sub} />}
    </span>
  );
}
export function Agent({ s }: { s: Pick<Session, "client"> }) {
  return (
    <span className="agent">
      <img src={icon(s)} width="25" height="25" alt="" />
      {client(s)}
    </span>
  );
}
export function Status({ name, tone }: { name: string; tone: Tone }) {
  const Icon = {
    good: CircleCheck,
    warn: CircleAlert,
    bad: CircleX,
    info: Clock,
    muted: CircleMinus,
  }[tone];
  return (
    <span className={"bui-status status " + tone}>
      <Icon size={15} aria-hidden />
      {name}
    </span>
  );
}
export function Cell({ name, sub }: { name: string; sub: ReactNode }) {
  return (
    <span>
      <strong>{name}</strong>
      <small>{sub}</small>
    </span>
  );
}
export const clock = (n: number) =>
  new Date(n).toLocaleTimeString(undefined, {
    hourCycle: "h23",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
export function Received({ time, sub }: { time?: number; sub?: string }) {
  if (time == null) return <span>—</span>;
  return (
    <span className="time">
      {clock(time)}
      <small>
        {sub ??
          new Date(time).toLocaleDateString(undefined, {
            month: "short",
            day: "numeric",
          })}
      </small>
    </span>
  );
}
