import type { Tone } from "../connection/contracts";
const statuses = {
  operational: ["Operational", "good"],
  no_incidents: ["No active incident reported", "muted"],
  unknown: ["Unknown", "muted"],
  under_maintenance: ["Maintenance", "info"],
  degraded_performance: ["Degraded performance", "warn"],
  incident: ["Provider incident", "warn"],
  partial_outage: ["Partial outage", "bad"],
  major_outage: ["Major outage", "bad"],
} satisfies Record<string, [string, Tone]>;
type State = keyof typeof statuses;
export type Provider = {
  name: "OpenAI" | "Anthropic" | "xAI";
  url: string;
  checked_at: string;
  observed_at?: string;
  services?: { name: string; status: State }[];
  error?: string;
};
export type Report = { version: 1; next_check: string; providers: Provider[] };
export function result(status: State) {
  const [name, tone] = statuses[status] ?? statuses.unknown;
  return { name, tone };
}
const priority: State[] = [
  "major_outage",
  "partial_outage",
  "incident",
  "degraded_performance",
  "under_maintenance",
  "unknown",
  "no_incidents",
  "operational",
];
export function overall(
  p: Provider,
  offline: boolean,
  refreshing: boolean,
): { name: string; tone: Tone } {
  if (refreshing) return { name: "Checking…", tone: "info" };
  if (offline || p.error)
    return p.observed_at ? { name: "Stale", tone: "warn" } : result("unknown");
  return result(
    priority.find((s) => p.services?.some((v) => v.status === s)) ?? "unknown",
  );
}
