import type { Observation } from "./describe";
import { Cell, Agent, Project, Status, Received } from "../shared/Cells";
export function EventCells({
  row,
  trace,
}: {
  row: Observation;
  trace: boolean;
}) {
  const { s, e, entry, type, action, link, result, tone } = row;
  return (
    <>
      <Received time={entry.received_ms} sub={trace ? undefined : s.display} />
      {trace ? (
        <>
          <span>{type}</span>
          <Cell name={action} sub={"#" + e.seq} />
          <span>{link}</span>
        </>
      ) : (
        <>
          <Agent s={s} />
          <Project s={s} />
          <Cell name={action} sub={link + " · #" + e.seq} />
        </>
      )}
      <Status name={result} tone={tone} />
    </>
  );
}
