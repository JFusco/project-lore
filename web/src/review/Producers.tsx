import { Agent } from "../shared/Cells";
import type { Draft } from "./review";

export function Producers({ draft }: { draft: Draft }) {
  const names = draft.client === "supervised" ? draft.producers : [draft.client];
  return (
    <span className="flex flex-wrap items-center gap-2">
      {names?.map((client) => <Agent key={client} s={{ client }} />)}
    </span>
  );
}
