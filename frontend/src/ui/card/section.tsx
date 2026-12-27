// A titled block of a detail screen.
export function UI_Card_Section(props: {
  title: string;
  count?: number; // beside the title unless 0
  description?: string;
  action?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <section aria-label={props.title} className="rounded-lg border border-slate-200 bg-white p-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <h2 className="text-base font-bold text-slate-900">{props.title}</h2>
            {!!props.count && <span className="rounded-full bg-sky-600 px-2.5 text-xs font-bold leading-5 text-white">{props.count}</span>}
          </div>
          {props.description && <p className="mt-1 text-xs text-slate-500">{props.description}</p>}
        </div>
        {props.action}
      </div>
      <div className="mt-4">{props.children}</div>
    </section>
  );
}
