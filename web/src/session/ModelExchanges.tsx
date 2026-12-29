import { useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import type { ModelMessage, Receipt } from "../connection/contracts";
import { FullValue } from "../shared/FullValue";

type Attempt = NonNullable<Receipt["attempt"]>;

const labels: Record<ModelMessage["state"], string> = {
  available: "Available",
  partial: "Partial",
  missing: "No receipt yet",
  unsupported: "Unsupported by this source",
  withheld: "Text retention off",
  omitted: "Content limit reached",
  redacted: "Redacted",
  truncated: "Truncated",
  disputed: "Disputed",
};

export function Message({ historical, item, context, request = false }: {
  item: ModelMessage;
  historical?: boolean;
  context: string;
  request?: boolean;
}) {
  const label = request
    ? item.kind === "reference" ? "Dispatch · Reference" : item.kind === "dispatch" ? "Dispatch" : "Prompt"
    : item.kind === "refusal" ? "Refusal" : "Reply";
  return (
    <div className="message">
      <span className="font-semibold">{label}</span>
      <div className="min-w-0">
        <p className="line-clamp-3 whitespace-pre-wrap wrap-anywhere">
          {item.value?.text || (historical && item.state === "missing" ? "Missing from source" : labels[item.state])}
        </p>
        <p className="mt-1 text-bui-label text-bui-muted wrap-anywhere">
          {request ? "Requested" : "Observed"} · {item.model || "Unknown"}
          {item.kind === "structured" && " · Structured excerpt"}
          {(item.state === "partial" || (historical && item.kind === "partial")) && " · Partial"}
          {item.state === "truncated" && " · Truncated"}
        </p>
      </div>
      {item.value && <FullValue label={label} value={item.value} context={context} />}
    </div>
  );
}

export function ModelExchanges({ attempt }: { attempt: Attempt }) {
  const [id, select] = useState<number>();
  const items = attempt.exchanges ?? [];
  const current = items.find((item) => item.id === id) ?? items.at(-1);
  const index = current ? items.indexOf(current) : -1;
  const context = current
    ? current.workflow + " · Turn " + current.turn + " · Exchange " + current.id
    : "";
  return (
    <section className="exchange" aria-label="Model exchanges">
      <div className="flex min-h-14 flex-wrap items-center gap-2 py-2">
        <h2 className="mr-auto text-base font-semibold tracking-tight">Model exchanges</h2>
        {current && (
          <span className="text-bui-label text-bui-muted" aria-live="polite">
            Turn {current.turn} · {index + 1} of {items.length}
          </span>
        )}
        {items.length > 1 && (
          <>
            <button aria-label="Previous exchange" className="step" disabled={!index}
              onClick={() => select(items[index - 1].id)}>
              <ChevronLeft size={16} />
            </button>
            <button aria-label="Next exchange" className="step" disabled={index === items.length - 1}
              onClick={() => select(items[index + 1].id)}>
              <ChevronRight size={16} />
            </button>
          </>
        )}
      </div>
      <p className="mb-3 text-bui-label text-bui-muted wrap-anywhere">
        Task {attempt.task.toString(36)} · Attempt {attempt.id.toString(36)}
        {attempt.parent && " · From attempt " + attempt.parent.toString(36)}
      </p>
      {attempt.omitted_turns && (
        <p className="mb-3" role="status">
          Exchange limit reached. Showing the first {items.length} turns.
          Turn and tool events continue below.
        </p>
      )}
      {attempt.gap && <p className="mb-3">Missing receipts. Check the original effect before continuing.</p>}
      {attempt.disputed && <p className="mb-3">Conflicting dispatch records. This attempt is disputed.</p>}
      {current ? (
        <div key={current.id}>
          <p className="mb-3 text-sm wrap-anywhere">
            <strong>{current.workflow}</strong> · {current.client} · {current.role} · {current.stage} · {current.origin}
          </p>
          <Message request item={current.request} context={context} />
          <Message item={current.reply} context={context} />
        </div>
      ) : (
        <p className="mb-4 text-sm">
          {attempt.declined ? "Handoff declined." : "No model exchange recorded yet."}
        </p>
      )}
    </section>
  );
}
