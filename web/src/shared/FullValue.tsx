import { useRef } from "react";
import { X } from "lucide-react";
import type { DisplayValue } from "../connection/contracts";

type Props = { label: string; value: DisplayValue; context: string };

export function FullValue({ label, value, context }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  return (
    <>
      <button
        className="value-link"
        onClick={() => dialog.current?.showModal()}
      >
        View {label.toLowerCase()}
      </button>
      <dialog className="bui-modal" ref={dialog} aria-label={label}>
        <div className="bui-modal-head">
          <h2 className="text-base font-semibold tracking-tight">{label}</h2>
          <button
            className="bui-modal-close"
            aria-label="Close"
            onClick={() => dialog.current?.close()}
          >
            <X size={20} aria-hidden />
          </button>
        </div>
        <div className="bui-modal-body" tabIndex={0}>
          <div className="mb-3 text-bui-label text-bui-muted">
            {context}
            {value.truncated && " · Truncated"}
            {value.redacted && " · Redacted"}
          </div>
          <p className="text-base leading-relaxed whitespace-pre-wrap">
            {value.text}
          </p>
        </div>
      </dialog>
    </>
  );
}
