import { useEffect, useRef, useState } from "react";
import { X } from "lucide-react";
import { postDecision } from "../connection/local";
import type { Detail } from "./review";

const actions = {
  approve: "Approve lesson",
  replace: "Replace lesson",
  reject: "Reject draft",
};
type Choice = { action: keyof typeof actions; review: string };

export function DecisionDialog({
  draft,
  refresh,
}: {
  draft: Detail;
  refresh: (note: string) => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const request = useRef<AbortController | null>(null);
  const [choice, choose] = useState<Choice>();
  const [text, edit] = useState("");
  const [error, report] = useState("");
  const [saving, save] = useState(false);
  useEffect(() => () => request.current?.abort(), []);
  const stale = choice && choice.review !== draft.review;
  const value = text.trim();
  const bytes = new TextEncoder().encode(value).length;
  const valid = value.length > 0 && bytes <= 480 && !/[\r\n]/.test(value);
  function start(action: Choice["action"]) {
    if (!draft.review) return;
    choose({ action, review: draft.review });
    edit(action === "approve" ? draft.suggestion ?? "" : "");
    report("");
    dialog.current?.showModal();
  }
  async function confirm() {
    if (!choice || stale || request.current || !valid) return;
    const controller = new AbortController();
    request.current = controller;
    save(true);
    try {
      const result = await postDecision(
        draft.id,
        JSON.stringify({ v: 1, ...choice, text: value }),
        controller.signal,
      );
      if (controller.signal.aborted) return;
      if (result.status === 400) {
        report("Use a single line of non-sensitive text, up to 480 bytes.");
        return;
      }
      if (result.status === 422) {
        report("This lesson has reached its version limit.");
        return;
      }
      dialog.current?.close();
      if (result.status === 409)
        refresh("The evidence changed. Review it again before deciding.");
      else if (result.ok)
        refresh(
          choice.action === "reject"
            ? "Draft rejected."
            : choice.action === "replace"
              ? "Lesson replaced."
              : "Lesson approved.",
        );
      else
        refresh(
          "Decision unconfirmed. Check the current version before retrying.",
        );
    } catch {
      if (!controller.signal.aborted)
        refresh(
          "Decision unconfirmed. Check the current version before retrying.",
        );
    } finally {
      request.current = null;
      save(false);
    }
  }
  return (
    <>
      {draft.review && (
        <div className="mt-6 flex flex-wrap justify-end gap-3 border-t border-(--line) pt-5">
          {!draft.latest && (
            <button className="bui-button" onClick={() => start("reject")}>
              {actions.reject}
            </button>
          )}
          <button
            className="bui-button"
            data-variant="primary"
            onClick={() => start(draft.latest ? "replace" : "approve")}
          >
            {draft.latest ? actions.replace : actions.approve}
          </button>
        </div>
      )}
      <dialog
        ref={dialog}
        className="bui-modal"
        aria-labelledby="decision-title"
        onClose={() => {
          choose(undefined);
          edit("");
          report("");
        }}
        onCancel={(e) => {
          if (saving) e.preventDefault();
        }}
      >
        <div className="bui-modal-head">
          <h2
            id="decision-title"
            className="text-base font-semibold tracking-tight"
          >
            {choice && actions[choice.action]}
          </h2>
          <button
            disabled={saving}
            aria-label="Close"
            className="bui-modal-close"
            onClick={() => dialog.current?.close()}
          >
            <X size={19} />
          </button>
        </div>
        <div className="bui-modal-body">
          <p className="mb-4 font-medium">{draft.summary}</p>
          {stale ? (
            <p role="alert">
              The evidence changed. Close this dialog and review the current
              draft.
            </p>
          ) : (
            <>
              <label
                htmlFor="decision-text"
                className="text-bui-label text-bui-muted"
              >
                {choice?.action === "reject"
                  ? "Reason for rejection"
                  : "Advice for future tasks"}
              </label>
              <textarea
                id="decision-text"
                rows={3}
                aria-describedby="decision-limit"
                autoComplete="off"
                spellCheck={false}
                disabled={saving}
                className="mt-2 block w-full rounded-bui-control border border-(--line) bg-bui-canvas px-3 py-3 text-base"
                value={text}
                onChange={(e) => {
                  edit(e.target.value);
                  report("");
                }}
              />
              <div
                id="decision-limit"
                className="mt-2 flex justify-between gap-3 text-xs text-bui-muted"
              >
                <span>One line, no secrets</span>
                <span>{bytes} / 480 bytes</span>
              </div>
              {error && (
                <p role="alert" className="bad mt-3">
                  {error}
                </p>
              )}
              <div className="mt-6 flex justify-end">
                <button
                  className="bui-button"
                  data-variant="primary"
                  disabled={saving || !valid}
                  onClick={() => void confirm()}
                >
                  {saving
                    ? "Saving…"
                    : choice?.action === "reject"
                      ? "Confirm rejection"
                      : choice?.action === "replace"
                        ? "Confirm replacement"
                        : "Confirm approval"}
                </button>
              </div>
            </>
          )}
        </div>
      </dialog>
    </>
  );
}
