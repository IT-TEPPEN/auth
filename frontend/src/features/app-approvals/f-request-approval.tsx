import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { describeApiError } from "@/features/common/api-error";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { displayTime } from "./display-time";
import { AppFact, Fact, Facts, KeyFact, ReplacesKeyNote, RepositoryFact } from "./facts";
import { requestAppApproval, useSWRAppRegistration } from "./requests";
import { TAppRegistration } from "./types";

const input = "rounded-md border border-slate-300 bg-white px-3 py-1.5 font-mono text-sm";
const primary = "rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50";
const secondary = "rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50";

// The app sends its owner here with ?user_code= to request the approval (ADR-026 §8). Without the
// code (RFC 8628 §3.3), they type the one the app shows.
export default function F_AppApprovals_Request() {
  const [params, setParams] = useSearchParams();
  const code = params.get("user_code") ?? "";
  const { data: registration, error, mutate } = useSWRAppRegistration(code);

  return (
    <div className="mx-auto max-w-3xl px-5 py-6">
      <h1 className="text-2xl font-bold text-slate-900">アプリの承認を申し込む</h1>
      <p className="mt-1 text-sm text-slate-600">
        アプリが鍵を登録しようとしています。自分が今始めたものか確かめて、管理者に承認を申し込みます。
      </p>
      <div className="mt-5 flex flex-col gap-4">
        {(!code || error) && <CodeForm key={code} code={code} onOpen={(user_code) => setParams({ user_code })} />}
        {error && (
          <p role="alert" className="text-sm text-red-600">
            {describeApiError(error).message}
          </p>
        )}
        {registration && (
          <section
            aria-label={`${registration.app.name} の承認`}
            className="flex flex-col gap-4 rounded-lg border border-slate-200 bg-white p-5"
          >
            <Registration registration={registration} onRequested={(r) => mutate(r, { revalidate: false })} />
          </section>
        )}
      </div>
    </div>
  );
}

function CodeForm(props: { code: string; onOpen: (code: string) => void }) {
  const [typed, setTyped] = useState(props.code);
  return (
    <form
      aria-label="確認コードで開く"
      className="flex flex-wrap items-end gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        props.onOpen(typed.trim());
      }}
    >
      <label className="text-sm">
        <span className="mb-1 block font-medium">アプリに出ている確認コード</span>
        <input
          className={`${input} w-44 uppercase`}
          type="text"
          placeholder="XXXX-XXXX"
          value={typed}
          onChange={(e) => setTyped(e.target.value)}
        />
      </label>
      <button type="submit" disabled={!typed.trim()} className={secondary}>
        開く
      </button>
    </form>
  );
}

function Registration(props: { registration: TAppRegistration; onRequested: (r: TAppRegistration) => void }) {
  const r = props.registration;
  const signedIn = useCacheSignInUser();
  if (signedIn.isLoading || signedIn.isError) return <></>;

  const undecided = r.status === "started" || r.status === "requested";
  if (undecided && new Date(r.expires_at) <= new Date()) {
    return (
      <>
        <State label="期限切れ" color="bg-slate-200 text-slate-700">
          期限が切れました。アプリの画面から、もう一度申し込んでください。
        </State>
        <Facts>
          <AppFact app={r.app} />
          <Fact label="期限">{displayTime(r.expires_at)}</Fact>
        </Facts>
      </>
    );
  }
  if (r.status === "started") {
    return (
      <>
        <Facts>
          <AppFact app={r.app} />
          <Fact label="始めた時刻">
            {displayTime(r.started_at)}（{minutesAgo(r.started_at)}）
          </Fact>
          <Fact label="送り元">
            <span className="font-mono">{r.from}</span>
          </Fact>
          <KeyFact thumbprint={r.key_thumbprint} />
        </Facts>
        {r.app.owners.includes(signedIn.data.id) ? (
          <RequestForm registration={r} onRequested={props.onRequested} />
        ) : (
          <p className="text-sm text-slate-600">申し込めるのは、アプリの持ち主だけです。持ち主に、この画面を開いてもらってください。</p>
        )}
      </>
    );
  }
  return (
    <>
      {r.status === "requested" && (
        <State label="承認待ち" color="bg-amber-100 text-amber-800">
          申し込みました。管理者が決めると、アプリに自動で伝わります。
        </State>
      )}
      {r.status === "approved" && (
        <State label="承認済み" color="bg-emerald-100 text-emerald-800">
          管理者が承認しました。
        </State>
      )}
      {r.status === "rejected" && (
        <State label="断られた" color="bg-slate-200 text-slate-700">
          管理者が断りました。
        </State>
      )}
      <Facts>
        <AppFact app={r.app} />
        {r.repository_url && <RepositoryFact url={r.repository_url} />}
        {r.requested_at && <Fact label="申し込んだ時刻">{displayTime(r.requested_at)}</Fact>}
        {r.status === "requested" && <Fact label="期限">{displayTime(r.expires_at)}</Fact>}
        {r.decided_at && <Fact label="決めた時刻">{displayTime(r.decided_at)}</Fact>}
      </Facts>
      {r.status === "requested" && (
        <p className="text-xs text-slate-500">この画面は閉じてかまいません。同じ URL を開くと、状態を見られます。</p>
      )}
    </>
  );
}

function minutesAgo(at: string) {
  const minutes = Math.floor((Date.now() - new Date(at).getTime()) / 60_000);
  return minutes < 1 ? "たった今" : `${minutes} 分前`;
}

function State(props: { label: string; color: string; children: React.ReactNode }) {
  return (
    <p className="flex flex-wrap items-center gap-2 text-sm">
      <span className={`whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium ${props.color}`}>{props.label}</span>
      {props.children}
    </p>
  );
}

function RequestForm(props: { registration: TAppRegistration; onRequested: (r: TAppRegistration) => void }) {
  const r = props.registration;
  const [repositoryUrl, setRepositoryUrl] = useState(r.app.approval?.repository_url ?? "");
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);

  const send = async () => {
    setMessage("");
    setSending(true);
    try {
      props.onRequested((await requestAppApproval(r.user_code, { repository_url: repositoryUrl.trim() })).data);
    } catch (err) {
      const { message, fields } = describeApiError(err);
      setMessage(fields.repository_url ?? message);
      setSending(false);
    }
  };

  return (
    <form
      aria-label="承認を申し込む"
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        send();
      }}
    >
      <p role="note" className="rounded-md bg-amber-50 p-3 text-sm text-amber-900">
        このアプリの画面で「承認を申し込む」を押した覚えがなければ、申し込まないでください。他人の鍵が登録されるおそれがあります。
      </p>
      {r.app.approval && <ReplacesKeyNote thumbprint={r.app.approval.key_thumbprint} />}
      <div>
        <label className="text-sm">
          <span className="mb-1 block font-medium">
            リポジトリの URL<span className="ml-2 text-xs font-normal text-red-700">必須</span>
          </span>
          <input
            className={`${input} w-full`}
            type="text"
            inputMode="url"
            placeholder="https://"
            value={repositoryUrl}
            onChange={(e) => setRepositoryUrl(e.target.value)}
          />
        </label>
        <p className="mt-1 text-xs text-slate-500">
          管理者がソースコードを見て判断します。管理者が読めるようにしておいてください。社内にコードがないアプリは、配布元のページの URL
          を入れます。
        </p>
      </div>
      {message && (
        <p role="alert" className="text-sm text-red-600">
          {message}
        </p>
      )}
      <div className="flex gap-2">
        <button type="submit" disabled={sending || !repositoryUrl.trim()} className={primary}>
          申し込む
        </button>
        <Link to="/" className={secondary}>
          やめる
        </Link>
      </div>
    </form>
  );
}
