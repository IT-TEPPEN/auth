import { useState } from "react";
import { useSWRConfig } from "swr";
import { TAppAbilities } from "@/features/apps/abilities";
import { TApp } from "@/features/apps/types";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { withdrawAppApproval } from "./requests";

const displayTime = (at: string) => new Date(at).toLocaleString();

// Whether an administrator approved the app, and how the app asks to be (ADR-026 §8). Only an
// administrator withdraws the approval.
export default function F_AppApprovals_OfApp(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const accountLabel = useAccountLabel();
  const { mutate } = useSWRConfig();
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);

  const withdraw = async () => {
    if (
      !confirm(`アプリ「${app.name}」の承認を外しますか。鍵も消え、アプリはもう一度申し込んで承認を受けるまで、承認がない状態になります。`)
    )
      return;
    setMessage("");
    setSending(true);
    try {
      await withdrawAppApproval(app.id);
    } catch (err) {
      setMessage(describeApiError(err).message);
    } finally {
      await mutate(`/api/v3/apps/${encodeURIComponent(app.id)}`);
      // The grants approved because the app is approved stop with the approval.
      await mutate(`/api/v3/apps/${encodeURIComponent(app.id)}/grants`);
      await mutate("/api/v3/apps");
      setSending(false);
    }
  };

  return (
    <div className="flex flex-col gap-3 text-sm">
      {app.approval ? (
        <div className="flex flex-wrap items-start justify-between gap-3">
          <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5">
            <dt className="text-slate-500">状態</dt>
            <dd>
              <span className="whitespace-nowrap rounded bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">承認済み</span>
            </dd>
            <dt className="text-slate-500">承認した人</dt>
            <dd>
              {accountLabel(app.approval.approved_by)}（{displayTime(app.approval.approved_at)}）
            </dd>
            <dt className="text-slate-500">鍵の指紋</dt>
            <dd className="break-all font-mono text-xs">{app.approval.key_thumbprint}</dd>
          </dl>
          {abilities.admin && (
            <button
              type="button"
              disabled={sending}
              className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50 disabled:opacity-50"
              onClick={withdraw}
            >
              承認を外す
            </button>
          )}
        </div>
      ) : (
        <p className="text-slate-600">
          <span className="mr-2 whitespace-nowrap rounded bg-slate-200 px-2 py-0.5 text-xs font-medium text-slate-700">未承認</span>
          まだ承認されていません。
        </p>
      )}
      {!app.approval && (
        <p className="text-xs text-slate-500">
          アプリが鍵を作り、<span className="font-mono">POST /oauth2/device_authorization</span>{" "}
          で申し込むと、確認コードが出ます。そのコードを管理者に伝えると、管理者が確かめて承認します。もう一度申し込んで承認されると、鍵が入れ替わります。
        </p>
      )}
      {message && (
        <p role="alert" className="text-red-600">
          {message}
        </p>
      )}
    </div>
  );
}
