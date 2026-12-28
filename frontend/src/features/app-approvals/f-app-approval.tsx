import { useState } from "react";
import { useSWRConfig } from "swr";
import { TAppAbilities } from "@/features/apps/abilities";
import { useSWRApp } from "@/features/apps/requests";
import { TApp, TAppApprovalRequest } from "@/features/apps/types";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { UI_Dialog } from "@/ui/dialog";
import { displayTime } from "./display-time";
import { Fact, Facts, KeyFact, RepositoryFact } from "./facts";
import F_AppApprovals_RequestForm from "./f-request-form";
import { withdrawAppApproval } from "./requests";

const badge = "whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium";

// Whether an administrator approved the app, and the owners' last request (ADR-026 §8). Only an owner
// requests the approval, and only an administrator withdraws it.
export default function F_AppApprovals_OfApp(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const accountLabel = useAccountLabel(app.approval ? [app.approval.approved_by] : []);
  const { mutate } = useSWRConfig();
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);
  const [requesting, setRequesting] = useState(false);
  const refreshApp = useSWRApp(app.id).mutate;
  const request = app.approval_request;
  const owner = abilities.me !== null && app.owners.includes(abilities.me);

  const withdraw = async () => {
    if (
      !confirm(`アプリ「${app.name}」の承認を外しますか。鍵も消え、持ち主がもう一度申し込んで承認を受けるまで、承認がない状態になります。`)
    )
      return;
    setMessage("");
    setSending(true);
    try {
      await withdrawAppApproval(app.id);
    } catch (err) {
      setMessage(describeApiError(err).message);
    } finally {
      await refreshApp();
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
          <Facts>
            <Fact label="状態">
              <span className={`${badge} bg-emerald-100 text-emerald-800`}>承認済み</span>
            </Fact>
            <Fact label="承認した人">
              {accountLabel(app.approval.approved_by)}（{displayTime(app.approval.approved_at)}）
            </Fact>
            <RepositoryFact url={app.approval.repository_url} />
            <KeyFact thumbprint={app.approval.key_thumbprint} appUrl={app.approval.app_url} />
          </Facts>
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
          <span className={`mr-2 ${badge} bg-slate-200 text-slate-700`}>未承認</span>
          まだ承認されていません。
        </p>
      )}
      {request && <LastRequest request={request} />}
      {owner ? (
        <button
          type="button"
          className="self-start rounded-md border border-slate-300 bg-white px-3 py-1.5 hover:bg-slate-100"
          onClick={() => setRequesting(true)}
        >
          {request ? "申し込み直す" : app.approval ? "鍵を入れ替える" : "承認を申し込む"}
        </button>
      ) : (
        !app.approval && <p className="text-xs text-slate-500">申し込めるのは、アプリの持ち主だけです。</p>
      )}
      <UI_Dialog title="承認を申し込む" open={requesting} onClose={() => setRequesting(false)}>
        <F_AppApprovals_RequestForm
          app={app}
          onRequested={() => {
            setRequesting(false);
            refreshApp();
          }}
        />
      </UI_Dialog>
      {message && (
        <p role="alert" className="text-red-600">
          {message}
        </p>
      )}
    </div>
  );
}

function LastRequest(props: { request: TAppApprovalRequest }) {
  const r = props.request;
  const accountLabel = useAccountLabel([r.requested_by]);
  const [label, color, text] = r.rejected_at
    ? ["断られた", "bg-red-100 text-red-800", `管理者が ${displayTime(r.rejected_at)} に断りました。`]
    : new Date(r.expires_at) <= new Date()
      ? ["期限切れ", "bg-slate-200 text-slate-700", "管理者が決める前に、期限が切れました。"]
      : ["承認待ち", "bg-amber-100 text-amber-800", `管理者が決めるのを待っています（期限 ${displayTime(r.expires_at)}）。`];
  return (
    <section aria-label="最後の申し込み" className="flex flex-col gap-2 rounded-md bg-slate-50 p-3">
      <p>
        <span className={`mr-2 ${badge} ${color}`}>{label}</span>
        {text}
      </p>
      <Facts>
        <Fact label="申し込んだ人">
          {accountLabel(r.requested_by)}（{displayTime(r.requested_at)}）
        </Fact>
        <RepositoryFact url={r.repository_url} />
        <KeyFact thumbprint={r.key_thumbprint} appUrl={r.app_url} />
      </Facts>
    </section>
  );
}
