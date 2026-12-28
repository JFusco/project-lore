import { useEffect, useState } from "react";
import type { Page } from "./contracts";

import { readLocal } from "./local";
export function useRecent() {
  const [page, setPage] = useState<Page | null>();
  useEffect(() => {
    let active = true,
      timer: number | undefined,
      previous: string | undefined;
    const cancel = new AbortController();
    async function refresh() {
      try {
        const response = await readLocal("/api/recent", cancel.signal);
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
