// /oauth2/authorize sends the browser here when an administrator stopped the app (ADR-026 §4).
export default function StoppedAppPage() {
  return (
    <div className="mx-auto max-w-xl px-5 py-16">
      <div className="rounded-lg border border-slate-200 bg-white p-8 text-center">
        <h1 className="text-xl font-bold text-slate-900">このアプリは、今は使えません</h1>
        <p className="mt-3 text-sm text-slate-600">管理者がアプリを止めているため、サインインできません。</p>
        <p className="mt-1 text-sm text-slate-600">再開の予定は、アプリの担当者か管理者に確かめてください。</p>
      </div>
    </div>
  );
}
