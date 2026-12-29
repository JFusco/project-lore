import type { Application, Receipt, Tone } from "../connection/contracts";

export type Draft = {
  id: number;
  kind: "recovery" | "decision" | "correction";
  client: Receipt["client"] | "supervised";
  producers?: Receipt["client"][];
  suggestion?: string;
  state: string;
  summary: string;
  reason: string;
  objection?: string;
  support: number[];
  persistent_failures: number[] | null;
};
export type Detail = Draft & {
  review?: string;
  latest?: {
    id: number;
    revision: number;
    state: string;
    advice?: string;
    reason?: string;
  };
  cases: {
    application?: Application;
    id: number;
    session: number;
    client?: Receipt["client"];
    check?: string;
    origin?: string;
    call?: number;
    outcome: string;
  }[];
  reviewed: number[];
};

export const kind = {
  recovery: "Recovery",
  decision: "Decision",
  correction: "Correction",
};
const states: Record<string, [string, Tone]> = {
  pending: ["Pending", "info"],
  collecting: ["Collecting", "muted"],
  blocked: ["Blocked", "warn"],
  approved: ["Approved", "good"],
  rejected: ["Rejected", "muted"],
  contradicted: ["Contradicted", "bad"],
  expired: ["Expired", "muted"],
  suspended: ["Suspended", "warn"],
};
export function status(state: string) {
  const [name, tone] = states[state] ?? ["Unknown", "muted"];
  return { name, tone };
}

const outcomes: Record<string, [string, Tone]> = {
  baseline_failed: ["Baseline failed", "warn"],
  verified_recovery: ["Verified recovery", "good"],
  failure_persisted: ["Failure persisted", "bad"],
  unchanged: ["Unchanged", "muted"],
  disputed: ["Disputed", "warn"],
  inconclusive: ["Inconclusive", "muted"],
  submitted: ["Submitted", "info"],
};
export function outcome(value: string) {
  const [name, tone] = outcomes[value] ?? ["Unknown", "muted"];
  return { name, tone };
}
