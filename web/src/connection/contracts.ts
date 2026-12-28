export type Tone = "muted" | "good" | "info" | "warn" | "bad";
export type Operation =
  | "search"
  | "agent"
  | "mcp"
  | "unsupported"
  | "build"
  | "test"
  | "read"
  | "write"
  | "shell"
  | "wait";
export type Entry = {
  event: {
    kind: string;
    seq: number;
    turn: number;
    owner?: number;
    call?: number;
    op?: Operation;
    agent?: number;
    result?: string;
    exit?: number;
    target?: number;
    wait_for?: number;
  };
  received_ms: number;
  conflicted: boolean;
};
export type Call = {
  call: number;
  turn: number;
  operation: Operation;
  agent?: number;
  target?: number;
  wait_for?: number;
  tool_response: string;
  process: string;
  exit?: number;
  exited_on_turn?: number;
  effect_check: string;
  checked_on_turn?: number;
  disputed: boolean;
  has_wait?: boolean;
};
export type DisplayValue = {
  model?: string;
  input_tokens?: number;
  output_tokens?: number;
  cached_input_tokens?: number;
  text: string;
  redacted?: boolean;
  truncated?: boolean;
};
export type CheckLink = { group: number; case: number; call: number };
export type Receipt = {
  checks?: CheckLink[];
  values?: Record<number, DisplayValue>;
  id: number;
  client: "codex-cli" | "codex-desktop" | "claude-code";
  status: string;
  tone: Tone;
  title?: string;
  project?: number;
  entries: Entry[];
  snapshot: {
    turns: { turn: number; status: string }[];
    calls: Call[];
    unresolved_calls: number;
    coverage?: ({ operation: Operation } & (
      | { state: "measured"; calls: number }
      | { state: "unknown" | "unsupported" | "pending" | "missing" }
    ))[];
  };
};
export type Page = { demo: boolean; more: boolean; sessions: Receipt[] };
