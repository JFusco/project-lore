import { FullValue } from "../../shared/FullValue";
import { client } from "../../session/session";
import type { Observation } from "../describe";

export function CallValues({ row }: { row: Observation }) {
  const { s, call } = row;
  if (!call || call.disputed || !s.values) return null;
  const values = s.entries.flatMap(({ event: e, conflicted }) => {
    if (conflicted || (e.owner || e.turn) !== call.turn || e.call !== call.call)
      return [];
    const label =
      e.kind === "call.started"
        ? "Input"
        : e.kind === "call.returned"
          ? "Output"
          : undefined;
    const value = s.values?.[e.seq];
    return label && value ? [{ label, value, seq: e.seq }] : [];
  });
  if (!values.length) return null;
  return (
    <section className="detail-group">
      <h3>Tool details</h3>
      <div className="links">
        {values.map(({ label, value, seq }) => (
          <div className="value-row" key={seq}>
            <div className="flex items-center justify-between gap-4">
              <span className="font-medium">{label}</span>
              <FullValue
                value={value}
                label={label}
                context={client(s) + " · " + row.link + " · #" + seq}
              />
            </div>
            <p className="mt-1 line-clamp-2 text-bui-muted wrap-anywhere">
              {value.text}
            </p>
          </div>
        ))}
      </div>
    </section>
  );
}
