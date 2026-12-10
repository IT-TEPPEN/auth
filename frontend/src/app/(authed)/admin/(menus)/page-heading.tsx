export function AdminPageHeading(props: { title: string; description: string }) {
  return (
    <div>
      <h1 className="text-2xl font-bold text-slate-900">{props.title}</h1>
      <p className="mt-1 text-sm text-slate-600">{props.description}</p>
    </div>
  );
}
