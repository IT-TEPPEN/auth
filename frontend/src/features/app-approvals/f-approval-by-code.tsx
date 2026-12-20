import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { useRefreshApps } from "@/features/apps/requests";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { approveAppRegistration, rejectAppRegistration, useSWRAppRegistration } from "./requests";
import { TAppRegistration } from "./types";

const input = "w-44 rounded-md border border-slate-300 bg-white px-3 py-1.5 font-mono text-sm uppercase";
const displayTime = (at: string) => new Date(at).toLocaleString();

// An administrator looks up an app's request by the code the app showed, and approves or rejects
// it (ADR-026 §8). The link the app shows fills the code in with ?user_code=.
export default function F_AppApprovals_ByCode() {
  const [params] = useSearchParams();
  const [typed, setTyped] = useState(params.get("user_code") ?? "");
  const [code, setCode] = useState(typed.trim());
  const { data: registration, error, mutate } = useSWRAppRegistration(code);
  const refreshApps = useRefreshApps();

  return (
    <div className="flex flex-col gap-4">
      <form
        aria-label="確認コードで開く"
        className="flex flex-wrap items-end gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          setCode(typed.trim());
        }}
      >
        <label className="text-sm">
          <span className="mb-1 block font-medium">確認コード</span>
          <input className={input} type="text" placeholder="XXXX-XXXX" value={typed} onChange={(e) => setTyped(e.target.value)} />
        </label>
        <button
          type="submit"
          disabled={!typed.trim()}
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50"
        >
          確かめる
        </button>
      </form>
      {code && error && (
        <p role="alert" className="text-sm text-red-600">
          {describeApiError(error).message}
        </p>
      )}
      {code && registration && (
        <Registration
          registration={registration}
          onDecided={(r) => {
            mutate(r, { revalidate: false });
            refreshApps();
          }}
        />
      )}
    </div>
  );
}

function Registration(props: { registration: TAppRegistration; onDecided: (r: TAppRegistration) => void }) {
  const r = props.registration;
  const accountLabel = useAccountLabel();
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);
  const expired = r.status === "requested" && new Date(r.expires_at) <= new Date();

  const decide = async (change: (code: string) => Promise<{ data: TAppRegistration }>, question: string) => {
    if (!confirm(question)) return;
    setMessage("");
    setSending(true);
    try {
      props.onDecided((await change(r.user_code)).data);
    } catch (err) {
      setMessage(describeApiError(err).message);
    } finally {
      setSending(false);
    }
  };

  return (
    <section aria-label={`申し込み ${r.user_code}`} className="flex flex-col gap-3 rounded-lg border border-slate-200 bg-white p-4">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-mono text-sm">{r.user_code}</span>
        <StatusBadge registration={r} expired={expired} />
      </div>
      <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 text-sm">
        <dt className="text-slate-500">アプリ</dt>
        <dd>
          <Link to={`/apps/${r.app.id}`} className="text-sky-700 hover:underline">
            {r.app.name}
          </Link>
          <span className="ml-2 font-mono text-xs text-slate-500">{r.app.id}</span>
        </dd>
        <dt className="text-slate-500">持ち主</dt>
        <dd className="whitespace-pre-line">{r.app.owners.map(accountLabel).join("\n")}</dd>
        <dt className="text-slate-500">送り元</dt>
        <dd className="font-mono">{r.from}</dd>
        <dt className="text-slate-500">申し込み</dt>
        <dd>{displayTime(r.requested_at)}</dd>
        <dt className="text-slate-500">期限</dt>
        <dd>{displayTime(r.expires_at)}</dd>
        <dt className="text-slate-500">鍵の指紋</dt>
        <dd className="break-all font-mono text-xs">{r.key_thumbprint}</dd>
        {r.decided_by !== null && r.decided_at && (
          <>
            <dt className="text-slate-500">決めた人</dt>
            <dd>
              {accountLabel(r.decided_by)}（{displayTime(r.decided_at)}）
            </dd>
          </>
        )}
      </dl>
      {r.status === "requested" && !expired && (
        <>
          {r.app.approval && (
            <p role="note" className="rounded-md bg-amber-50 p-3 text-sm text-amber-900">
              このアプリは承認済みです（鍵の指紋 <span className="break-all font-mono text-xs">{r.app.approval.key_thumbprint}</span>
              ）。承認すると、鍵がこの申し込みの鍵に入れ替わり、いまの鍵は使えなくなります。
            </p>
          )}
          <p className="text-sm text-slate-600">
            アプリの持ち主に、申し込んだのがこのアプリで、送り元が合っているかを確かめてから承認してください。
          </p>
          <div className="flex gap-2">
            <button
              type="button"
              disabled={sending}
              className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
              onClick={() =>
                decide(
                  approveAppRegistration,
                  r.app.approval
                    ? `アプリ「${r.app.name}」を承認しますか。いまの鍵は使えなくなります。`
                    : `アプリ「${r.app.name}」を承認しますか。`,
                )
              }
            >
              承認する
            </button>
            <button
              type="button"
              disabled={sending}
              className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50"
              onClick={() => decide(rejectAppRegistration, `アプリ「${r.app.name}」の申し込みを断りますか。`)}
            >
              断る
            </button>
          </div>
        </>
      )}
      {expired && (
        <p className="text-sm text-slate-600">期限が切れたので、承認も断りもできません。アプリにもう一度申し込んでもらってください。</p>
      )}
      {message && (
        <p role="alert" className="text-sm text-red-600">
          {message}
        </p>
      )}
    </section>
  );
}

function StatusBadge(props: { registration: TAppRegistration; expired: boolean }) {
  const [label, color] = props.expired
    ? ["期限切れ", "bg-slate-200 text-slate-700"]
    : {
        requested: ["承認待ち", "bg-amber-100 text-amber-800"],
        approved: ["承認した", "bg-emerald-100 text-emerald-800"],
        rejected: ["断った", "bg-slate-200 text-slate-700"],
      }[props.registration.status];
  return <span className={`whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium ${color}`}>{label}</span>;
}
