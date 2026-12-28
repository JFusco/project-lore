import { useEffect, useState } from "react";
import { readLocal } from "../connection/local";
import type { Report } from "./report";

// One request at a time. The local endpoint also coalesces visible tabs.
export function useHealth() {
  const [report, setReport] = useState<Report>();
  const [offline, setOffline] = useState(false);
  useEffect(() => {
    let request: AbortController | undefined, timer: number | undefined;
    function pause() {
      request?.abort();
      window.clearTimeout(timer);
    }
    async function poll() {
      pause();
      if (document.hidden) return;
      const current = new AbortController();
      request = current;
      try {
        const response = await readLocal("/api/health", current.signal);
        const data: Report = await response.json();
        if (current.signal.aborted) return;
        setReport(data);
        setOffline(false);
        timer = window.setTimeout(
          poll,
          Math.max(
            1000,
            Math.min(60000, Date.parse(data.next_check) - Date.now() + 100),
          ),
        );
      } catch {
        if (current.signal.aborted) return;
        setOffline(true);
        timer = window.setTimeout(poll, 60000);
      }
    }
    document.addEventListener("visibilitychange", poll);
    void poll();
    return () => {
      pause();
      document.removeEventListener("visibilitychange", poll);
    };
  }, []);
  return { report, offline };
}
