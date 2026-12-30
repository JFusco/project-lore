import { useEffect, useState } from "react";
import { readLocal } from "../connection/local";
import type { Draft, Detail } from "./review";

type View = { items: Draft[]; detail?: Detail };
type State = { request: { id?: number }; view?: View | null };

// Keep selection stable as imports arrive. A missing selection must never
// transfer an open decision to the next item in the list.
export function useReview(demo: boolean, initial?: number, preferPending = true) {
  const [{ request, view }, setState] = useState<State>({ request: { id: initial } });
  useEffect(() => {
    const selection = request.id;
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
          (preferPending ? items.find((item) => item.state === "pending")?.id : undefined) ??
          items[0]?.id;
        const detail: Detail | undefined =
          id && items.some((d) => d.id === id)
            ? await (await readLocal("/api/review", signal, id)).json()
            : undefined;
        if (signal.aborted) return;
        if (detail && detail.id !== id) throw Error();
        setState((current) => current.request === request ? {
          request: selection === undefined && id !== undefined ? { id } : request,
          view: {
            items: items.map((item) => (item.id === detail?.id ? detail : item)),
            detail,
          },
        } : current);
      } catch {
        if (signal.aborted) return;
        setState((current) => current.request === request ? { request, view: null } : current);
      }
      if (!demo) timer = window.setTimeout(refresh, 4000);
    }
    void refresh();
    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [request, demo, preferPending]);
  return {
    view,
    selection: request.id,
    select: (id: number) => {
      // A fresh request identity also invalidates earlier reads when returning to the same draft.
      setState((current) => current.request.id === id ? current : {
        request: { id },
        view: current.view && { items: current.view.items },
      });
    },
    reload: () => setState((current) => ({ request: { id: current.request.id } })),
  };
}
