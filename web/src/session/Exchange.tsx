import { useState } from "react";
import { ChevronLeft, ChevronRight, User } from "lucide-react";
import { client, icon, type Session } from "./session";
import { ModelExchanges } from "./ModelExchanges";
import { FullValue } from "../shared/FullValue";
import type { DisplayValue } from "../connection/contracts";

export function Exchange({ s }: { s: Session }) {
  const [turn, choose] = useState<number>();
  const turns = s.snapshot.turns;
  if (s.attempt) return <ModelExchanges attempt={s.attempt} />;
  if (!turns.length) return null;
  const selected =
    turns.find((t) => t.turn === turn) ?? turns[turns.length - 1];
  const current = turns.indexOf(selected);
  const text = (...kinds: string[]) => {
    const row = s.entries.find(
      (r) => r.event.turn === selected.turn && kinds.includes(r.event.kind),
    );
    return !row || row.conflicted || selected.status === "conflict"
      ? undefined
      : s.values?.[row.event.seq];
  };
  const request = text("turn.started");
  const answer = text("turn.completed", "turn.failed");
  const usage = [
    request?.model,
    answer?.input_tokens != null &&
      answer.input_tokens.toLocaleString() + " input tokens",
    answer?.cached_input_tokens != null &&
      answer.cached_input_tokens.toLocaleString() + " cached",
    answer?.output_tokens != null &&
      answer.output_tokens.toLocaleString() + " output tokens",
  ].filter(Boolean);
  function message(label: string, value?: DisplayValue) {
    const request = label === "Request";
    return (
      <div className="message">
        <span className="inline-flex items-center gap-2 font-semibold">
          {request ? (
            <User aria-hidden size={18} />
          ) : (
            <img alt="" width={19} height={19} src={icon(s)} />
          )}
          {request ? "You" : s.client === "claude-code" ? "Claude" : "Codex"}
        </span>
        <p className="line-clamp-2 wrap-anywhere">
          {value?.text ||
            (request
              ? "Request unavailable"
              : selected.status === "interrupted"
                ? "Turn interrupted · no recorded response"
                : "Response unavailable")}
          {value?.truncated && " …"}
        </p>
        {value?.text && (
          <FullValue
            label={label}
            value={value}
            context={client(s) + " · Turn " + selected.turn}
          />
        )}
      </div>
    );
  }
  if (!s.values || !Object.keys(s.values).length)
    return (
      <p className="mb-6 text-bui-label text-bui-muted">
        Request and response text unavailable for this session.
      </p>
    );
  return (
    <section className="exchange" aria-label="Request and response">
      <div className="flex min-h-14 items-center gap-2">
        <h2 className="mr-auto text-base font-semibold tracking-tight">
          Request &amp; response
        </h2>
        <span className="text-bui-label text-bui-muted" aria-live="polite">
          Turn {selected.turn}
        </span>
        {turns.length > 1 && (
          <>
            <button
              aria-label="Previous turn"
              className="step"
              disabled={!current}
              onClick={() => choose(turns[current - 1].turn)}
            >
              <ChevronLeft size={16} />
            </button>
            <button
              aria-label="Next turn"
              className="step"
              disabled={current === turns.length - 1}
              onClick={() => choose(turns[current + 1].turn)}
            >
              <ChevronRight size={16} />
            </button>
          </>
        )}
      </div>
      {message("Request", request)}
      {message("Response", answer)}
      {!!usage.length && (
        <p className="mb-3 text-xs text-bui-muted wrap-anywhere">
          {usage.join(" · ")}
        </p>
      )}
    </section>
  );
}
