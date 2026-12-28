import { useEffect, useState } from "react";
import { readLocal } from "../connection/local";
import type { Report } from "./report";

// One request at a time. The local endpoint also coalesces visible tabs.
export function useHealth() {
  const [report, setReport] = useState<Report>();
  const [offline, setOffline] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  useEffect(() => {
    let request: AbortController | undefined, timer: number | undefined;
    let nextCheck: number | undefined;
    function pause() {
      request?.abort();
      window.clearTimeout(timer);
    }
    async function poll() {
      pause();
      if (document.hidden) return;
      if (nextCheck !== undefined) {
        const remaining = nextCheck - Date.now();
        if (remaining <= 0) setRefreshing(true);
        else timer = window.setTimeout(() => setRefreshing(true), remaining);
      }
      const current = new AbortController();
      request = current;
      let delay = 60000;
      try {
        const response = await readLocal("/api/health", current.signal);
        const data: Report = await response.json();
        if (current.signal.aborted) return;
        nextCheck = Date.parse(data.next_check);
        setReport(data);
        setOffline(false);
        delay = Math.max(1000, Math.min(60000, nextCheck - Date.now() + 100));
      } catch {
        if (current.signal.aborted) return;
        setOffline(true);
      }
      window.clearTimeout(timer);
      setRefreshing(false);
      timer = window.setTimeout(poll, delay);
    }
    document.addEventListener("visibilitychange", poll);
    void poll();
    return () => {
      pause();
      document.removeEventListener("visibilitychange", poll);
    };
  }, []);
  return { report, offline, refreshing };
}
