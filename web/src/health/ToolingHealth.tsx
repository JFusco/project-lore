import { ArrowUpRight, ChevronDown, RefreshCw } from "lucide-react";
import { Status, clock } from "../shared/Cells";
import { overall, result, type Provider } from "./report";
import { useHealth } from "./useHealth";

const brands = {
  OpenAI: ["codex", "Codex"],
  Anthropic: ["claude-code", "Claude Code"],
  xAI: ["grok-build", "Grok"],
};

function ProviderRow({
  p,
  offline,
  refreshing,
}: {
  p: Provider;
  offline: boolean;
  refreshing: boolean;
}) {
  const [icon, client] = brands[p.name];
  const outdated = refreshing || offline || !!p.error;
  return (
    <details className="group border-b border-(--line) last:border-0">
      <summary className="grid cursor-pointer list-none grid-cols-[1fr_auto] items-center gap-3 px-4 py-5 hover:bg-bui-selected md:grid-cols-[1.1fr_1fr_0.6fr_auto] md:px-6 [&::-webkit-details-marker]:hidden">
        <span className="flex items-center gap-3">
          <img
            width="34"
            height="34"
            alt=""
            className="rounded-bui-control"
            src={"/" + icon + ".png"}
          />
          <span>
            <strong className="block font-semibold">{client}</strong>
            <span className="text-bui-label text-bui-muted">{p.name}</span>
          </span>
        </span>
        <span className="col-span-full md:col-span-1">
          <Status {...overall(p, offline, refreshing)} />
        </span>
        <span className="text-bui-label text-bui-muted tabular-nums">
          <span className="md:hidden">Checked </span>
          <time dateTime={p.checked_at}>{clock(Date.parse(p.checked_at))}</time>
        </span>
        <ChevronDown
          aria-hidden
          size={17}
          className="col-start-2 row-start-1 text-bui-muted group-open:rotate-180 md:col-auto md:row-auto"
        />
      </summary>
      <div className="border-t border-(--line) bg-(--page) px-4 py-4 md:px-6">
        {outdated && (
          <p className="mb-3 text-bui-label text-bui-muted">
            {refreshing
              ? "Checking for an updated report"
              : offline
                ? "Local connection unavailable"
                : p.error}
            .{" "}
            {p.observed_at
              ? "Last successful check " +
                new Date(p.observed_at).toLocaleString()
              : "No previous result."}
          </p>
        )}
        {p.services && (
          <dl className="grid gap-x-10 gap-y-3 md:grid-cols-2">
            {p.services.map((v) => (
              <div
                key={v.name}
                className="flex flex-wrap items-center justify-between gap-2"
              >
                <dt>{v.name}</dt>
                <dd>
                  {outdated ? (
                    <span className="text-bui-muted">
                      Previously {result(v.status).name.toLowerCase()}
                    </span>
                  ) : (
                    <Status {...result(v.status)} />
                  )}
                </dd>
              </div>
            ))}
          </dl>
        )}
        <a
          className="mt-4 inline-flex items-center gap-1 text-bui-label font-medium text-(--blue) hover:underline"
          href={p.url}
          target="_blank"
          rel="noreferrer"
        >
          {p.name} status page <ArrowUpRight size={14} aria-hidden />
        </a>
      </div>
    </details>
  );
}

export function ToolingHealth() {
  const { report, offline, refreshing } = useHealth();
  return (
    <main>
      <title>Tooling health · Lore</title>
      <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
        <h1 tabIndex={-1}>Tooling health</h1>
        <span className="inline-flex items-center gap-2 text-bui-label text-bui-muted">
          <RefreshCw size={14} aria-hidden />
          Checks every minute
        </span>
      </div>
      {!report ? (
        <p role="status">
          {offline
            ? "Status feeds unavailable. Retrying in one minute."
            : "Checking provider status…"}
        </p>
      ) : (
        <section
          aria-label="Provider status"
          className="overflow-hidden rounded-xl border border-(--line) bg-bui-field"
        >
          <div className="hidden grid-cols-[1.1fr_1fr_0.6fr_17px] gap-3 border-b border-(--line) bg-(--soft) px-6 py-3 text-bui-label font-medium text-bui-muted md:grid">
            <span>Client</span>
            <span>Reported status</span>
            <span>Last checked</span>
          </div>
          {report.providers.map((p) => (
            <ProviderRow
              key={p.name}
              p={p}
              offline={offline}
              refreshing={refreshing}
            />
          ))}
        </section>
      )}
      <p className="mt-4 text-bui-label text-bui-muted">
        Official service reports. Availability can vary by model and account.
        Grok shows provider-wide xAI incidents.
      </p>
    </main>
  );
}
