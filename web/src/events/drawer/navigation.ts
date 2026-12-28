export type Section =
  { kind: "overview" } | { kind: "history" } | { kind: "record"; seq: number };
export const names = {
  overview: "Event details",
  history: "Call history",
  record: "Event record",
};
export type Frame = { section: Section; trigger?: HTMLElement };

// Read the package's time and easing tokens once per drawer mount.
export function timings(reduced: boolean) {
  const style = getComputedStyle(document.documentElement);
  const token = (name: string) => style.getPropertyValue("--" + name).trim();
  function duration(name: string) {
    if (reduced) return 0;
    // CSS minification can rewrite milliseconds as fractional seconds.
    const raw = token("bui-drawer-" + name);
    return parseFloat(raw) / (raw.endsWith("ms") ? 1000 : 1);
  }
  function curve(suffix: string) {
    const raw = token("ease-bui-drawer" + suffix);
    return raw
      .slice(raw.indexOf("(") + 1, -1)
      .split(",")
      .map(Number) as [number, number, number, number];
  }
  const ease = curve("");
  return {
    enter: { duration: duration("enter"), ease },
    exit: { duration: duration("exit"), ease: curve("-close") },
    page: { duration: duration("page"), ease },
  };
}
