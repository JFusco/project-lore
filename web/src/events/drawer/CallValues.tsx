import { FullValue } from "../../shared/FullValue";
import { client } from "../../session/session";
import type { Observation } from "../describe";

export function CallValues({ row }: { row: Observation }) {
  const { s, call, entry, e } = row;
  if (entry.conflicted || call?.disputed) return null;
  if (!call && e.kind !== "call.returned") return null;
  const receipts = call
    ? s.entries.filter(
        ({ event: e, conflicted }) =>
          !conflicted && (e.owner || e.turn) === call.turn && e.call === call.call,
      )
    : [entry];
  const values = receipts.flatMap(({ event: e }) => {
    const label =
      e.kind === "call.started"
        ? "Input"
        : e.kind === "call.returned"
          ? "Output"
          : undefined;
    return label ? [{ label, value: s.values?.[e.seq], seq: e.seq }] : [];
  });
  if (!values.length) return null;
  return (
    <section className="detail-group">
      <h3>Tool details</h3>
      {!call && (
        <p className="mt-2 text-bui-label text-bui-muted">Call start missing</p>
      )}
      <div className="links">
        {values.map(({ label, value, seq }) => (
          <div className="value-row" key={seq}>
            <div className="flex items-center justify-between gap-4">
              <span className="font-medium">{label}</span>
              {value?.text && (
                <FullValue
                  value={value}
                  label={label}
                  context={client(s) + " · " + row.link + " · #" + seq}
                />
              )}
            </div>
            <p className="mt-1 line-clamp-2 text-bui-muted wrap-anywhere">
              {value?.text || label + " unavailable"}
            </p>
          </div>
        ))}
      </div>
    </section>
  );
}
