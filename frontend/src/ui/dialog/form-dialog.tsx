import { useId } from "react";

// A modal with a title and a close button, for a form that is filled in over a list.
export function UI_Dialog_Form(props: { title: string; onClose: () => void; children: React.ReactNode }) {
  const titleId = useId();
  return (
    <div className="fixed inset-0 z-500 grid place-items-center bg-black/20" onKeyDown={(e) => e.key === "Escape" && props.onClose()}>
      <div role="dialog" aria-modal="true" aria-labelledby={titleId} className="max-h-[90vh] w-[90%] overflow-y-auto rounded-lg bg-white p-8 md:w-[720px]">
        <div className="flex items-center justify-between">
          <h2 id={titleId} className="text-xl font-bold text-slate-900">
            {props.title}
          </h2>
          <button type="button" className="text-sm text-slate-600 hover:text-slate-900" onClick={props.onClose}>
            閉じる
          </button>
        </div>
        <div className="mt-6">{props.children}</div>
      </div>
    </div>
  );
}
