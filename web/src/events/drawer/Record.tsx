import type { Observation } from "../describe";
import { Status } from "../../shared/Cells";
export function Record({ row }: { row: Observation }) {
  return (
    <>
      <div className="flex items-center justify-between">
        <h2 className="text-lg">{row.action}</h2>
        <Status name={row.result} tone={row.tone} />
      </div>
      <p className="mt-2 text-bui-label text-bui-muted">
        {new Date(row.entry.received_ms).toLocaleString()} · {row.link}
      </p>
      <h3 className="mt-6">Normalized event</h3>
      <pre className="mt-3 rounded-bui-control bg-bui-canvas p-4 text-xs leading-relaxed whitespace-pre-wrap">
        {JSON.stringify(row.entry, null, 2)}
      </pre>
    </>
  );
}
