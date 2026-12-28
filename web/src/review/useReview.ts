import { useEffect, useState } from "react";
import { readLocal } from "../connection/local";
import type { Draft, Detail } from "./review";

type View = { items: Draft[]; detail?: Detail };

// Keep selection stable as imports arrive. A missing selection must never
// transfer an open decision to the next item in the list.
export function useReview(demo: boolean, initial?: number) {
  const [selection, select] = useState(initial);
  const [view, setView] = useState<View | null>();
  const [revision, advance] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    let timer: number | undefined;
    async function refresh() {
      try {
        const items: Draft[] = await (
          await readLocal("/api/review", signal)
        ).json();
        const id =
          selection ??
          items.find((item) => item.state === "pending")?.id ??
          items[0]?.id;
        const detail: Detail | undefined =
          id && items.some((d) => d.id === id)
            ? await (await readLocal("/api/review", signal, id)).json()
            : undefined;
        if (signal.aborted) return;
        if (detail && detail.id !== id) throw Error();
        if (selection === undefined && id !== undefined) select(id);
        setView({
          items: items.map((item) => (item.id === detail?.id ? detail : item)),
          detail,
        });
      } catch {
        if (signal.aborted) return;
        setView(null);
      }
      if (!demo) timer = window.setTimeout(refresh, 4000);
    }
    void refresh();
    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [selection, revision, demo]);
  return {
    view,
    selection,
    select,
    reload: () => {
      setView(undefined);
      advance((n) => n + 1);
    },
  };
}
