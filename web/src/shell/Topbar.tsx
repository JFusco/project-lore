import { LockKeyhole, Radio } from "lucide-react";
const tabs = ["Sessions", "Events", "Memory graph", "Review", "Health"] as const;
export type Tab = (typeof tabs)[number];
export function Topbar({
  tab,
  demo,
  onTab,
}: {
  tab: Tab;
  demo: boolean;
  onTab: (t: Tab) => void;
}) {
  return (
    <header>
      <div className="bar">
        <div className="brand">
          <svg viewBox="0 0 24 24" width="28" height="28" aria-hidden>
            <path
              fill="currentColor"
              d="M2 3.7 6.6 2v12.4l12-4.5v4.6L2 20.7zM9.6 3.6l4.7-1.8V8l-4.7 1.8zm.5 16.8L22 16v4l-7.1 2.6z"
            />
          </svg>
          Lore
        </div>
        <nav aria-label="Lore">
          {tabs.map((t) => (
            <button
              key={t}
              id={t.toLowerCase().replace(" ", "-")}
              aria-current={t === tab ? "page" : undefined}
              onClick={() => onTab(t)}
            >
              {t}
            </button>
          ))}
        </nav>
        <span id="mode">
          {tab === "Health" ? (
            <Radio size={15} aria-hidden />
          ) : (
            <LockKeyhole size={15} aria-hidden />
          )}
          {tab === "Health"
            ? "Public status feeds"
            : demo
              ? "Demo data"
              : tab === "Review"
                ? "Local review"
                : "Local · Read only"}
        </span>
      </div>
    </header>
  );
}
