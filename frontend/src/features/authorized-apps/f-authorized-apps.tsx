import { useState } from "react";
import { F_Apps_StoppedBadge } from "@/features/apps/badges";
import { displayTime } from "@/features/app-approvals/display-time";
import { describeApiError } from "@/features/common/api-error";
import { shortScopeLabels } from "@/features/consent/scope-labels";
import { UI_Dialog } from "@/ui/dialog";
import { lastUsed } from "./last-used";
import { stopAuthorizedApp, useSWRAuthorizedApps } from "./requests";
import { TAuthorizedApp } from "./types";

const allowedBy = (a: TAuthorizedApp) =>
  [a.app.approved && "管理者", a.consented && "あなた"].filter(Boolean).join("と");

// An approved app the person was never asked about has no consent to take back, only tokens to stop.
const stopLabel = (a: TAuthorizedApp) => (a.consented ? "取り消す" : "今のトークンを止める");

const afterStopping = (a: TAuthorizedApp) => {
  if (!a.app.approved) return "次に使うとき、もう一度許可を尋ねられます。";
  return a.scopes.includes("offline_access")
    ? "サインインは今までどおりできます。あなたがいないときに動くには、もう一度許可が要ります。"
    : "次に使うときは、尋ねられずにサインインできます。";
};

// The apps that can act for the person, whoever allowed them (ADR-026 §5); nothing while OIDC is off.
export default function F_AuthorizedApps() {
  const { data: apps, error, mutate } = useSWRAuthorizedApps();
  const [stopping, setStopping] = useState<TAuthorizedApp | null>(null);

  if (apps === "off" || (!apps && !error)) return null;

  return (
    <section aria-labelledby="authorized-apps">
      <h2 id="authorized-apps" className="font-bold text-slate-900">
        あなたの代わりに動けるアプリ
      </h2>
      <p className="mt-1 text-sm text-slate-600">覚えのないものや、もう使わないものは止めてください。</p>
      {error && (
        <p role="alert" className="mt-4 text-sm text-red-600">
          {describeApiError(error).message}
        </p>
      )}
      {apps?.length === 0 && (
        <p className="mt-4 rounded-lg border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          あなたの代わりに動けるアプリはありません。
        </p>
      )}
      {apps && apps.length > 0 && (
        <ul aria-labelledby="authorized-apps" className="mt-4 divide-y divide-slate-100 rounded-lg border border-slate-200 bg-white">
          {apps.map((a) => (
            <AppRow key={a.app.id} app={a} onStop={() => setStopping(a)} />
          ))}
        </ul>
      )}
      <UI_Dialog title={`「${stopping?.app.name ?? ""}」を止めますか`} open={stopping !== null} onClose={() => setStopping(null)}>
        {stopping && (
          <StopForm
            app={stopping}
            onCancel={() => setStopping(null)}
            onStopped={() => {
              setStopping(null);
              mutate();
            }}
          />
        )}
      </UI_Dialog>
    </section>
  );
}

function AppRow({ app: a, onStop }: { app: TAuthorizedApp; onStop: () => void }) {
  return (
    <li className="flex flex-col gap-3 p-5 sm:flex-row sm:items-center sm:gap-5">
      <span aria-hidden className="hidden size-10 shrink-0 place-items-center rounded-lg bg-sky-100 font-bold text-sky-700 sm:grid">
        {[...a.app.name][0]}
      </span>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <h3 className="font-medium text-slate-900">{a.app.name}</h3>
          {a.app.approved ? (
            <span className="rounded bg-emerald-100 px-2 py-0.5 text-xs text-emerald-800">承認済み</span>
          ) : (
            <span className="rounded bg-amber-100 px-2 py-0.5 text-xs text-amber-800">未承認</span>
          )}
          {a.app.stopped && <F_Apps_StoppedBadge />}
        </div>
        <p className="mt-0.5 text-xs text-slate-500">
          {allowedBy(a)}が許可
          <span className="mx-1.5">・</span>
          {a.last_used_at ? <span title={displayTime(a.last_used_at)}>最後に使ったのは {lastUsed(a.last_used_at)}</span> : "今は使われていません"}
        </p>
        <ul aria-label="できること" className="mt-2 flex flex-wrap gap-1.5 text-xs">
          {a.scopes.map((s) => (
            <li
              key={s}
              className={
                "rounded-full px-2.5 py-0.5 " + (s === "offline_access" ? "bg-amber-100 text-amber-800" : "bg-slate-100 text-slate-700")
              }
            >
              {shortScopeLabels[s] ?? <span className="font-mono">{s}</span>}
            </li>
          ))}
        </ul>
        {a.apis.length > 0 && (
          <dl aria-label="ほかのアプリでできること" className="mt-3 flex flex-col gap-1.5 text-xs">
            {a.apis.map((api) => (
              <div key={api.id} className="flex flex-wrap items-center gap-1.5">
                <dt className="mr-0.5 font-medium text-slate-600">{api.name}</dt>
                {api.scopes.map((s) => (
                  <dd key={s.name} className="rounded-2xl bg-sky-50 px-2.5 py-0.5 text-sky-800">
                    {s.description || <span className="font-mono">{s.name}</span>}
                  </dd>
                ))}
              </div>
            ))}
          </dl>
        )}
      </div>
      <button
        type="button"
        aria-label={`「${a.app.name}」：${stopLabel(a)}`}
        className="shrink-0 self-start whitespace-nowrap rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:border-red-300 hover:bg-red-50 sm:self-center"
        onClick={onStop}
      >
        {stopLabel(a)}
      </button>
    </li>
  );
}

function StopForm(props: { app: TAuthorizedApp; onCancel: () => void; onStopped: () => void }) {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  const stop = async () => {
    setMessage("");
    setBusy(true);
    try {
      await stopAuthorizedApp(props.app.app.id);
      props.onStopped();
    } catch (err) {
      setMessage(describeApiError(err).message);
      setBusy(false);
    }
  };

  return (
    <div className="flex flex-col gap-4">
      <ul className="list-disc space-y-1 pl-5 text-sm text-slate-700">
        <li>{props.app.consented ? "あなたの許可を消し、アプリの今のトークンを止めます。" : "アプリの今のトークンを止めます。"}</li>
        <li>{afterStopping(props.app)}</li>
        <li>止まりきるまで、最長 1 時間かかることがあります。</li>
      </ul>
      {message && (
        <p role="alert" className="text-sm text-red-600">
          {message}
        </p>
      )}
      <div className="flex justify-end gap-3">
        <button type="button" className="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-100" onClick={props.onCancel}>
          やめる
        </button>
        <button
          type="button"
          className="rounded-md bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-50"
          disabled={busy}
          onClick={stop}
        >
          {stopLabel(props.app)}
        </button>
      </div>
    </div>
  );
}
