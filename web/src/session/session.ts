import type { Receipt, Call } from "../connection/contracts";

export type Session = Receipt & { calls: Map<string, Call>; display: string };
export function sessions(receipts: Receipt[]): Session[] {
  return receipts.map((s) => {
    const suffix = String(s.id).slice(-6);
    const unique =
      receipts.filter((x) => String(x.id).endsWith(suffix)).length === 1;
    return {
      ...s,
      display: "S-" + (unique ? suffix : s.id),
      calls: new Map(s.snapshot.calls.map((c) => [c.turn + "/" + c.call, c])),
    };
  });
}
export const title = (s: Session) => s.title || "Session " + s.display;
export const client = (s: Pick<Session, "client">) =>
  ({
    "codex-cli": "Codex CLI",
    "codex-desktop": "Codex Desktop",
    "claude-code": "Claude Code",
  })[s.client];
export const icon = (s: Pick<Session, "client">) =>
  s.client === "claude-code" ? "/claude-code.png" : "/codex.png";
export const projects = [
  ["Northline", "Storefront"],
  ["Canopy", "Editorial"],
  ["Tidemark", "Catalog"],
];
export const project = (s: Session) =>
  projects[s.project ?? -1] || ["This checkout", "Approved"];
