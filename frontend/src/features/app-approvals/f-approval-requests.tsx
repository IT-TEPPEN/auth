import { useState } from "react";
import { useRefreshApps } from "@/features/apps/requests";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { UI_Card_Section } from "@/ui/card";
import { displayTime } from "./display-time";
import { AppFact, Fact, Facts, KeyFact, ReplacesKeyNote, RepositoryFact } from "./facts";
import { approveAppRegistration, rejectAppRegistration, useSWRApprovalRequests } from "./requests";
import { TApprovalRequest } from "./types";

// The approvals owners requested, which an administrator decides on (ADR-026 §8), oldest first. The
// oldest is open.
export default function F_AppApprovals_Requests() {
  return (
    <UI_Card_Section
      title="アプリの承認"
      count={useSWRApprovalRequests().data?.length}
      description="持ち主が申し込んだアプリです。リポジトリのコードを見て、承認するか断ります。"
    >
      <Requests />
    </UI_Card_Section>
  );
}

function Requests() {
  const { data: requests, error, mutate } = useSWRApprovalRequests();
  const refreshApps = useRefreshApps();
  const [toggled, setToggled] = useState<Record<string, boolean>>({});
  const [decided, setDecided] = useState("");

  if (error) {
    return (
      <p role="alert" className="text-sm text-red-600">
        {describeApiError(error).message}
      </p>
    );
  }
  if (!requests) return <></>;
  return (
    <div className="flex flex-col gap-3">
      {decided && (
        <p role="status" className="rounded-md bg-slate-100 p-3 text-sm text-slate-700">
          {decided}
        </p>
      )}
      {requests.length === 0 && <p className="text-sm text-slate-500">決めていない申し込みはありません。</p>}
      {requests.map((r, i) => {
        const open = toggled[r.user_code] ?? i === 0;
        return (
          <Request
            key={r.user_code}
            request={r}
            open={open}
            onToggle={() => setToggled({ ...toggled, [r.user_code]: !open })}
            onDecided={(message) => {
              setDecided(message);
              mutate();
              refreshApps();
            }}
          />
        );
      })}
    </div>
  );
}

function Request(props: { request: TApprovalRequest; open: boolean; onToggle: () => void; onDecided: (message: string) => void }) {
  const r = props.request;
  const accountLabel = useAccountLabel();
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);

  const decide = async (change: (code: string) => Promise<unknown>, question: string, done: string) => {
    if (!confirm(question)) return;
    setMessage("");
    setSending(true);
    try {
      await change(r.user_code);
      props.onDecided(done);
    } catch (err) {
      setMessage(describeApiError(err).message);
      setSending(false);
    }
  };

  return (
    <section
      aria-label={`${r.app.name} の申し込み`}
      className={`rounded-lg border bg-white ${props.open ? "border-sky-300" : "border-slate-200"}`}
    >
      <button
        type="button"
        aria-expanded={props.open}
        className="flex w-full flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3 text-left text-sm"
        onClick={props.onToggle}
      >
        <span className="font-bold text-slate-900">{r.app.name}</span>
        {r.app.approval && (
          <span className="whitespace-nowrap rounded bg-sky-100 px-2 py-0.5 text-xs font-medium text-sky-800">鍵の入れ替え</span>
        )}
        <span className="text-slate-500">
          {accountLabel(r.requested_by)}・{displayTime(r.requested_at)} に申し込み
        </span>
        <span className="ml-auto text-sky-700">{props.open ? "閉じる" : "開く"}</span>
      </button>
      {props.open && (
        <div className="flex flex-col gap-3 px-4 pb-4">
          <Facts>
            <AppFact app={r.app} />
            <Fact label="申し込んだ人">{accountLabel(r.requested_by)}</Fact>
            <Fact label="持ち主">
              <span className="whitespace-pre-line">{r.app.owners.map(accountLabel).join("\n")}</span>
            </Fact>
            <RepositoryFact url={r.repository_url} />
            <Fact label="送り元">
              <span className="font-mono">{r.from}</span>
            </Fact>
            <KeyFact thumbprint={r.key_thumbprint} />
            <Fact label="期限">{displayTime(r.expires_at)}</Fact>
          </Facts>
          {r.app.approval && <ReplacesKeyNote thumbprint={r.app.approval.key_thumbprint} />}
          <div className="flex gap-2">
            <button
              type="button"
              disabled={sending}
              className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
              onClick={() =>
                decide(
                  approveAppRegistration,
                  `アプリ「${r.app.name}」を承認しますか。${r.app.approval ? "いまの鍵は使えなくなります。" : ""}`,
                  `アプリ「${r.app.name}」を承認しました。`,
                )
              }
            >
              承認する
            </button>
            <button
              type="button"
              disabled={sending}
              className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50 disabled:opacity-50"
              onClick={() =>
                decide(
                  rejectAppRegistration,
                  `アプリ「${r.app.name}」の申し込みを断りますか。`,
                  `アプリ「${r.app.name}」の申し込みを断りました。`,
                )
              }
            >
              断る
            </button>
          </div>
          {message && (
            <p role="alert" className="text-sm text-red-600">
              {message}
            </p>
          )}
        </div>
      )}
    </section>
  );
}
