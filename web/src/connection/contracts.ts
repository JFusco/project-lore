export type Tone = "muted" | "good" | "info" | "warn" | "bad";
type Operation = "read" | "write" | "shell" | "wait";
export type Entry = {
  event: {
    kind: string;
    seq: number;
    turn: number;
    owner?: number;
    call?: number;
    op?: Operation;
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
export type Receipt = {
  values?: Record<number, DisplayValue>;
  id: number;
  client: "codex-cli" | "codex-desktop";
  status: string;
  tone: Tone;
  title?: string;
  project?: number;
  entries: Entry[];
  snapshot: {
    turns: { turn: number; status: string }[];
    calls: Call[];
    unresolved_calls: number;
  };
};
export type Page = { demo: boolean; more: boolean; sessions: Receipt[] };
