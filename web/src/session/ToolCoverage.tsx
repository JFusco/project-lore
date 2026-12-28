import type { Session } from "./session";
import { names } from "./operations";
const states = {
  pending: "Pending",
  missing: "Result missing",
  unsupported: "Unsupported",
  unknown: "Unknown",
};
export function ToolCoverage({ s }: { s: Session }) {
  const items = s.snapshot.coverage;
  if (!items?.length) return null;
  return (
    <details className="group mb-4 rounded-bui-control border border-(--line) bg-bui-field px-4 text-bui-label">
      <summary className="cursor-pointer py-3 font-medium">
        Tool coverage
      </summary>
      <dl className="grid grid-cols-2 gap-x-4 gap-y-3 border-t border-(--line) py-3 md:grid-cols-3 lg:grid-cols-6">
        {items.map((c) => (
          <div key={c.operation}>
            <dt className="text-bui-muted">{names[c.operation]}</dt>
            <dd className="mt-1 font-medium">
              {c.state === "measured"
                ? c.calls + " " + (c.calls === 1 ? "call" : "calls")
                : states[c.state]}
            </dd>
          </div>
        ))}
      </dl>
    </details>
  );
}
