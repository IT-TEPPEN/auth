export function AdminPageHeading(props: { title: string; description: string; action?: React.ReactNode }) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">{props.title}</h1>
        <p className="mt-1 text-sm text-slate-600">{props.description}</p>
      </div>
      {props.action}
    </div>
  );
}
