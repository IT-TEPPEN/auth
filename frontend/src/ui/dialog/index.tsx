import { useEffect, useRef } from "react";

// A modal dialog: the page behind it cannot be used until it closes (Esc or the close button).
export function UI_Dialog(props: { title: string; open: boolean; onClose: () => void; children: React.ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (props.open && !dialog.open) {
      // jsdom, where the tests run, has no showModal.
      if (typeof dialog.showModal === "function") dialog.showModal();
      else dialog.setAttribute("open", "");
    }
    if (!props.open && dialog.open) {
      if (typeof dialog.close === "function") dialog.close();
      else dialog.removeAttribute("open");
    }
  }, [props.open]);

  return (
    <dialog
      ref={ref}
      aria-label={props.title}
      onClose={props.onClose}
      className="m-auto w-full max-w-lg rounded-lg p-0 shadow-xl backdrop:bg-black/30"
    >
      {props.open && (
        <div className="p-6">
          <div className="flex items-start justify-between gap-4">
            <h2 className="text-lg font-bold text-slate-900">{props.title}</h2>
            <button type="button" aria-label="閉じる" className="text-slate-400 hover:text-slate-700" onClick={props.onClose}>
              ✕
            </button>
          </div>
          <div className="mt-4">{props.children}</div>
        </div>
      )}
    </dialog>
  );
}
