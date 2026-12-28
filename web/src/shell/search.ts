import type { Observation } from "../events/describe";
import { client, project, title, type Session } from "../session/session";
import type { initial } from "./Filters";

export function matches(row: Session | Observation, f: typeof initial) {
  const s = "s" in row ? row.s : row;
  if (f.agent && client(s) !== f.agent) return false;
  if (f.kind && ("s" in row ? row.type : s.status) !== f.kind) return false;
  if (!f.text) return true;
  const extra =
    "s" in row
      ? [
          ...("exit" in row && "effect" in row ? [row.exit, row.effect] : []),
          row.action,
          row.e.kind,
          row.result,
          row.type,
          row.link,
          "#" + row.e.seq,
        ]
      : [s.status];
  return [title(s), s.display, s.id, client(s), ...project(s), ...extra]
    .join(" ")
    .toLowerCase()
    .includes(f.text.trim().toLowerCase());
}
