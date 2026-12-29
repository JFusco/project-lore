import { ApplicationTrail } from "../shared/Application";
import type { Receipt } from "../connection/contracts";
import { Status } from "../shared/Cells";
import { status, outcome } from "../review/review";

type Repair = NonNullable<Receipt["repair"]>;

export function RepairEvidence({
  repair,
  onReview,
}: {
  repair: Repair;
  onReview: () => void;
}) {
  const layout = repair.check === "json-layout-v1";
  return (
    <section className="mt-6 rounded-xl border border-(--line) bg-bui-field p-5 sm:p-7" aria-label="Repair evidence">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="text-base font-semibold tracking-tight">Independent verification</h2>
        <Status {...outcome(repair.outcome)} />
      </div>
      <p className="mt-2 leading-relaxed text-bui-muted">
        {layout
          ? "The baseline failed the JSON layout suite. The check requires unchanged data, two-space indentation and one final newline."
          : "The original file failed the exact comparison. The check requires the same target, expected bytes and prerequisites."}
      </p>
      <div className="mt-6 rounded-bui-control bg-(--soft) p-4">
        <div className="flex flex-wrap items-center gap-3">
          <h3 className="text-sm font-semibold">Lesson evidence</h3>
          <Status {...status(repair.state)} />
          <span className="ml-auto text-bui-label text-bui-muted">
            {repair.support} independent {repair.support === 1 ? "recovery" : "recoveries"}
          </span>
        </div>
        {repair.application && <ApplicationTrail item={repair.application} />}
        <p className="mt-3">{repair.explanation}</p>
      </div>
      <div className="mt-5 flex flex-wrap items-center justify-between gap-3">
        <p className="text-xs text-bui-muted">Case {repair.case} · Verification summary only</p>
        <button className="bui-button" onClick={onReview}>Review evidence</button>
      </div>
    </section>
  );
}
