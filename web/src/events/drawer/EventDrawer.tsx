import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { motion, useReducedMotion, AnimatePresence } from "motion/react";
import { ChevronLeft, X } from "lucide-react";
import { describe, type Observation } from "../describe";
import { LinkRow, Overview } from "./Overview";
import { Record } from "./Record";
import { names, timings, type Frame, type Section } from "./navigation";

import type { CheckLink } from "../../connection/contracts";
type Props = {
  onReview: (link: CheckLink) => void;
  row: Observation;
  onClose: () => void;
  onSession?: () => void;
};
export function EventDrawer({ row, onClose, onSession, onReview }: Props) {
  const reduced = !!useReducedMotion();
  const speed = useMemo(() => timings(reduced), [reduced]);
  const ref = useRef<HTMLDialogElement>(null);
  const [closing, close] = useState(false);
  const [path, setPath] = useState<Frame[]>([
    { section: { kind: "overview" } },
  ]);
  const restore = useRef<HTMLElement>(null);
  const related = row.call
    ? row.s.entries
        .map((entry) => describe(row.s, entry))
        .filter((r) => r.call === row.call)
    : [];
  const current = path.length - 1;
  useLayoutEffect(() => {
    const dialog = ref.current!;
    dialog.showModal();
    return () => dialog.close();
  }, []);
  useLayoutEffect(() => {
    const trigger = restore.current;
    restore.current = null;
    const heading = ref.current?.querySelector<HTMLElement>(
      "#drawer-title-" + path[current].section.kind,
    );
    (trigger?.isConnected ? trigger : heading)?.focus({ preventScroll: true });
  }, [path, current]);
  function open(section: Section) {
    const trigger =
      document.activeElement instanceof HTMLElement
        ? document.activeElement
        : undefined;
    setPath([...path, { section, trigger }]);
  }
  function back() {
    if (!current) return;
    restore.current = path[current].trigger ?? null;
    setPath(path.slice(0, -1));
  }
  const outside = reduced ? 0 : "calc(100% + 80px)";
  const dismiss = () => (reduced ? onClose() : close(true));
  return (
    <dialog
      className="event-dialog"
      ref={ref}
      aria-labelledby={"drawer-title-" + path[current].section.kind}
      onCancel={(e) => {
        if (e.target !== e.currentTarget) return;
        e.preventDefault();
        dismiss();
      }}
      onClick={(e) => {
        if (e.target === ref.current) dismiss();
      }}
    >
      <motion.div
        className="bui-drawer panel"
        initial={{ x: outside }}
        animate={{ x: closing ? outside : 0 }}
        transition={closing ? speed.exit : speed.enter}
        onAnimationComplete={() => {
          if (closing) onClose();
        }}
      >
        <button id="close" aria-label="Close details" onClick={dismiss}>
          <X size={19} />
        </button>
        <AnimatePresence initial={false}>
          {path.map(({ section }, i) => {
            const active = current === i,
              parent = path[i - 1]?.section;
            const item =
              section.kind === "record"
                ? (related.find((r) => r.e.seq === section.seq) ?? row)
                : row;
            return (
              <motion.div
                key={section.kind}
                className="sheet"
                inert={!active}
                aria-hidden={!active}
                initial={{ x: reduced ? 0 : "100%" }}
                animate={{ x: active || reduced ? "0%" : "-20%" }}
                exit={{ x: reduced ? 0 : "100%" }}
                transition={speed.page}
              >
                <div className="bui-drawer-head">
                  {parent && (
                    <button
                      className="return"
                      onClick={back}
                      aria-label={"Back to " + names[parent.kind]}
                    >
                      <ChevronLeft size={16} />
                      {names[parent.kind]}
                    </button>
                  )}
                  <h2
                    tabIndex={-1}
                    id={active ? "drawer-title-" + section.kind : undefined}
                    className={parent ? "centered" : ""}
                  >
                    {names[section.kind]}
                  </h2>
                </div>
                <div className="bui-drawer-page">
                  {section.kind === "overview" ? (
                    <Overview
                      row={row}
                      related={related}
                      onReview={onReview}
                      open={open}
                      onSession={onSession}
                    />
                  ) : section.kind === "history" ? (
                    <>
                      <h3>
                        {row.link} · {row.call?.operation}
                      </h3>
                      <div className="links">
                        {related.map((r) => (
                          <LinkRow
                            key={r.e.seq}
                            label={r.action}
                            detail={"#" + r.e.seq + " · Turn " + r.e.turn}
                            open={() => open({ kind: "record", seq: r.e.seq })}
                          />
                        ))}
                      </div>
                    </>
                  ) : (
                    <Record row={item} />
                  )}
                </div>
              </motion.div>
            );
          })}
        </AnimatePresence>
      </motion.div>
    </dialog>
  );
}
