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
export type ModelMessage = {
  kind: string;
  model?: string;
  state: "available" | "partial" | "missing" | "unsupported" | "withheld" | "omitted" | "redacted" | "truncated" | "disputed";
  value?: DisplayValue;
};
export type ModelExchange = {
  id: number;
  turn: number;
  client: string;
  origin: string;
  role: string;
  stage: string;
  workflow: string;
  request: ModelMessage;
  reply: ModelMessage;
};
export type Application = {
  lesson: number;
  version: number;
  receiver: number;
  action: "matched" | "different" | "unknown";
  state: string;
};

export type Receipt = {
  repair?: {
    application?: Application;
    group: number;
    case: number;
    check: "exact-v1" | "json-layout-v1";
    outcome: string;
    state: string;
    explanation: string;
    support: number;
  };
  attempt?: {
    task: number;
    id: number;
    parent?: number;
    declined?: boolean;
    disputed?: boolean;
    gap?: boolean;
    omitted_turns?: number;
    prompt?: {
      state: "pending" | "empty" | "reference" | "context" | "offer" | "choose" | "recovery";
      confirmed: boolean;
      lessons?: { id: number; version: number; sent: boolean }[];
    };
    desktop?: {
      checked: boolean;
      drift: boolean;
      disputed: boolean;
      stop_reported: boolean;
    };
    exchanges?: ModelExchange[];
  };
  checks?: CheckLink[];
  values?: Record<number, DisplayValue>;
  id: number;
  received_ms?: number;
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
export type Page = { history?: SeedHistory; demo: boolean; more: boolean; sessions: Receipt[] };

export type SeedBatch = {
  id: number;
  checkout: string;
  revision: string;
  source: string;
  state: "preview" | "paused" | "complete";
  days: number;
  until: number;
  content: boolean;
  eligible: number;
  excluded: number;
  oversized: number;
  unsupported: number;
  bytes: number;
  cursor: number;
  added: number;
};

export type ImportedExchange = ModelExchange & {
    batch: number;
    at: number;
    parent: string;
    revision: string;
    live?: number;
    disputed?: boolean;
    copies?: ImportedExchange[];
};

export type SeedHistory = {
  batches: SeedBatch[];
  records: ImportedExchange[];
};
