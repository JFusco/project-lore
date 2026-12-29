import type { Receipt } from "../connection/contracts";

type Delivery = NonNullable<NonNullable<Receipt["attempt"]>["prompt"]>;

const labels: Record<Delivery["state"], string> = {
  pending: "No first-prompt result recorded",
  empty: "No context sent",
  reference: "Local reference only",
  context: "Reviewed guidance",
  offer: "Handoff offer · Only the operator can choose Continue",
  choose: "Several handoffs matched · Task selection required",
  recovery: "Recovery warning · Reconcile before continuing",
};

export function PromptDelivery({ delivery }: { delivery: Delivery }) {
  const attempted = delivery.state !== "pending" && delivery.state !== "empty";
  const lessons = delivery.lessons ?? [];
  return (
    <section className="exchange" aria-label="First prompt">
      <div className="flex min-h-14 flex-wrap items-center gap-2 py-3">
        <h2 className="mr-auto text-base font-semibold tracking-tight">First prompt</h2>
        <span className="text-bui-label text-bui-muted">
          {delivery.confirmed ? "First request confirmed" : attempted ? "Receipt unknown" : "No delivery attempt"}
        </span>
      </div>
      <div className="grid gap-2 border-t border-[var(--line)] py-4 text-sm leading-relaxed">
        <span className="font-semibold">{labels[delivery.state]}</span>
        {lessons.map((l) => (
          <p key={l.id} className="wrap-anywhere">
            Lesson {l.id.toString(36)} · Version {l.version} · {l.sent
              ? delivery.confirmed ? "Observed before action" : "Delivery attempted"
              : "Selected only"}
          </p>
        ))}
        {attempted && <p className="text-bui-label text-bui-muted">
          {delivery.confirmed
            ? "The first request contained this context once. Check the later repair separately."
            : "The receiver might have missed this context. No exposure credit was given."}
        </p>}
      </div>
    </section>
  );
}
