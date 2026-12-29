import type { Application } from "../connection/contracts";

const action = {
  matched: "Edit matched the rule",
  different: "Edit differed from the rule",
  unknown: "Application unverified",
};

export function ApplicationTrail({ item }: { item: Application }) {
  return (
    <div className="mt-3 grid gap-1 text-bui-label leading-relaxed wrap-anywhere">
      <strong>Version {item.version} · {action[item.action]}</strong>
      <span className="text-bui-muted">
        First request confirmed · Session S-{item.receiver}
      </span>
      {item.state === "contradicted" && (
        <span className="warn">
          This version was withdrawn from recall. Review the failed check before replacing it.
        </span>
      )}
    </div>
  );
}
