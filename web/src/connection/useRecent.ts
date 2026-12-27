import { useEffect, useState } from "react";
import type { Page } from "./contracts";

// Read the private launch key once, outside the render/Strict Mode cycle.
function launchKey() {
  if (location.protocol !== "http:") return;
  try {
    const key = location.hash.slice(1) || sessionStorage.getItem("lore-key");
    history.replaceState(null, "", location.pathname);
    if (key) sessionStorage.setItem("lore-key", key);
    return key;
  } catch {
    return;
  }
}
const key = launchKey();
export function useRecent() {
  const [page, setPage] = useState<Page | null>();
  useEffect(() => {
    let active = true,
      timer: number | undefined,
      previous: string | undefined;
    const cancel = new AbortController();
    async function refresh() {
      try {
        if (!key) {
          setPage(null);
          return;
        }
        const response = await fetch("/api/recent", {
          headers: { Authorization: "Bearer " + key },
          cache: "no-store",
          redirect: "error",
          signal: AbortSignal.any([cancel.signal, AbortSignal.timeout(10000)]),
        });
        if (!response.ok) throw Error();
        const text = await response.text();
        if (!active) return;
        if (text !== previous) {
          const next: Page = JSON.parse(text);
          setPage(next);
          previous = text;
          if (next.demo) return;
        }
      } catch {
        if (!active) return;
        setPage(null);
        previous = undefined;
      }
      timer = window.setTimeout(refresh, 4000);
    }
    void refresh();
    return () => {
      active = false;
      cancel.abort();
      window.clearTimeout(timer);
    };
  }, []);
  return page;
}
