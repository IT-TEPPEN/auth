import { useState } from "react";
import { displayTime } from "@/features/app-approvals/display-time";
import { describeApiError } from "@/features/common/api-error";
import { scopeLabels } from "@/features/consent/scope-labels";
import { stopAuthorizedApp, useSWRAuthorizedApps } from "./requests";
import { TAuthorizedApp } from "./types";

const small = "whitespace-nowrap rounded-md border border-slate-300 bg-white px-2 py-1 text-xs text-red-700 hover:bg-slate-100 disabled:opacity-50";

const allowedBy = (a: TAuthorizedApp) =>
  [a.app.approved && "管理者", a.consented && "あなた"].filter(Boolean).join("と");

// An approved app the person was never asked about has no consent to take back, only tokens to stop.
const stopLabel = (a: TAuthorizedApp) => (a.consented ? "取り消す" : "今のトークンを止める");

const afterStopping = (a: TAuthorizedApp) => {
  if (!a.app.approved) return "次にサインインするとき、もう一度許可を尋ねられます。";
  const again = "管理者が承認したアプリなので、次は尋ねられずにサインインできます。";
  return a.scopes.includes("offline_access") ? `${again}あなたがいないときに動くことは、もう一度許可を尋ねられます。` : again;
};

// The apps that can act for the person, whoever allowed them (ADR-026 §5); nothing while OIDC is off.
export default function F_AuthorizedApps() {
  const { data: apps, error, mutate } = useSWRAuthorizedApps();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");

  if (apps === "off" || (!apps && !error)) return null;

  const stop = async (a: TAuthorizedApp) => {
    if (!window.confirm(`「${a.app.name}」が、あなたの代わりに動くのを止めます。${afterStopping(a)}`)) return;
    setMessage("");
    setBusy(true);
    try {
      await stopAuthorizedApp(a.app.id);
    } catch (err) {
      setMessage(describeApiError(err).message);
    } finally {
      await mutate();
      setBusy(false);
    }
  };

  return (
    <section aria-labelledby="authorized-apps" className="mx-auto flex max-w-4xl flex-col gap-3 px-5">
      <h2 id="authorized-apps" className="text-lg font-bold text-slate-900">
        あなたの代わりに動けるアプリ
      </h2>
      <div className="text-sm text-slate-700">
        <p>あなたの名前で情報を受け取り、操作できるアプリです。覚えのないものや、もう使わないものは止めてください。</p>
        <ul className="mt-1 list-disc pl-6">
          <li>「取り消す」：あなたの許可を消し、アプリの今のトークンを止めます。管理者が確認していないアプリは、次に使うとき、もう一度許可を尋ねられます。</li>
          <li>「今のトークンを止める」：管理者が承認したアプリです。止めても、次に使うときは尋ねられずにサインインできます。</li>
          <li>どちらも、渡し済みのアクセストークンが切れるまで（最長 1 時間）は、アプリが動くことがあります。</li>
        </ul>
      </div>
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {describeApiError(error).message}
        </p>
      )}
      {message && (
        <p role="alert" className="text-sm text-red-600">
          {message}
        </p>
      )}
      {apps?.length === 0 && <p className="text-sm text-slate-500">あなたの代わりに動けるアプリはありません。</p>}
      {apps && apps.length > 0 && (
        <div className="overflow-x-auto">
          <table aria-labelledby="authorized-apps" className="w-full text-left text-sm">
            <thead className="text-xs text-slate-500">
              <tr>
                {["アプリ", "できること", "許した人", "最後に使った", ""].map((h) => (
                  <th key={h} className="whitespace-nowrap py-1 pr-4 font-normal">
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-200">
              {apps.map((a) => (
                <tr key={a.app.id} className="align-top">
                  <td className="py-2 pr-4">
                    <span className="font-medium">{a.app.name}</span>
                    <span className="block whitespace-nowrap text-xs text-slate-500">{a.app.approved ? "承認済み" : "管理者未確認"}</span>
                  </td>
                  <td className="py-2 pr-4">
                    <ul className="list-disc pl-4">
                      {a.scopes.map((s) => (
                        <li key={s}>{scopeLabels[s] ?? <span className="font-mono">{s}</span>}</li>
                      ))}
                    </ul>
                  </td>
                  <td className="whitespace-nowrap py-2 pr-4">{allowedBy(a)}</td>
                  <td className="whitespace-nowrap py-2 pr-4">{a.last_used_at ? displayTime(a.last_used_at) : "—"}</td>
                  <td className="py-2 text-right">
                    <button type="button" className={small} disabled={busy} aria-label={`「${a.app.name}」：${stopLabel(a)}`} onClick={() => stop(a)}>
                      {stopLabel(a)}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
