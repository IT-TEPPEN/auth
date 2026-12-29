import { useState } from "react";
import { useSearchParams } from "react-router";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { scopeLabels } from "./scope-labels";
import { decideAuthorization, resumeAuthorization, useSWRAuthorizationRequest } from "./requests";

const primary = "rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50";
const secondary = "rounded-md border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-100 disabled:opacity-50";

// /oauth2/authorize sends the browser here, with ?authorization_request=, when an app no
// administrator approved asks for more than the person has allowed it (ADR-026 §5), or an approved
// app asks for offline_access the person has not allowed this year (ADR-027 §6).
export default function F_Consent() {
  const [params] = useSearchParams();
  const id = params.get("authorization_request") ?? "";
  const { data: request, error } = useSWRAuthorizationRequest(id);
  const accountLabel = useAccountLabel(request?.app.owners ?? []);
  const [deciding, setDeciding] = useState(false);
  const [decisionError, setDecisionError] = useState("");

  const decide = (decision: "allow" | "refuse") => {
    setDeciding(true);
    setDecisionError("");
    decideAuthorization(id, decision)
      .then(() => resumeAuthorization(id))
      .catch((err) => {
        setDecisionError(describeApiError(err).message);
        setDeciding(false);
      });
  };

  if (!id || error) {
    return (
      <Page>
        <p role="alert" className="text-sm text-red-600">
          {error ? describeApiError(error).message : "サインインの要求がありません。アプリからやり直してください。"}
        </p>
      </Page>
    );
  }
  if (!request) return <Page />;

  return (
    <Page>
      <section aria-label={`${request.app.name} に渡すもの`} className="flex flex-col gap-4">
        <p className="text-sm text-slate-700">
          <span className="font-bold">{request.app.name}</span> が、あなたとしてサインインし、次のものを受け取ろうとしています。
        </p>
        {request.app.approved ? (
          <p role="note" className="rounded-md border border-slate-200 bg-white p-3 text-sm text-slate-700">
            管理者が承認したアプリです。あなたがいないときも動くため、許可を確かめています。
          </p>
        ) : (
          <p role="note" className="rounded-md border border-amber-300 bg-amber-50 p-3 text-sm text-amber-900">
            このアプリは管理者が確認していません。作った人を確かめ、覚えのないアプリなら許可しないでください。
          </p>
        )}
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 text-sm">
          <dt className="text-slate-500">作った人</dt>
          <dd className="whitespace-pre-line">{request.app.owners.map(accountLabel).join("\n")}</dd>
          <dt className="text-slate-500">アプリの ID</dt>
          <dd className="font-mono text-xs leading-5">{request.app.id}</dd>
        </dl>
        <ul aria-label="受け取るもの" className="list-disc rounded-lg border border-slate-200 bg-white py-3 pl-9 pr-4 text-sm">
          {request.scopes.map((s) => (
            <li key={s}>{scopeLabels[s] ?? <span className="font-mono">{s}</span>}</li>
          ))}
        </ul>
        {request.apis.length > 0 && (
          <section aria-labelledby="other-apis" className="flex flex-col gap-3">
            <h2 id="other-apis" className="text-sm text-slate-700">
              ほかのアプリでも、あなたとして次のことをします。
            </h2>
            <ul aria-labelledby="other-apis" className="divide-y divide-slate-100 rounded-lg border border-slate-200 bg-white text-sm">
              {request.apis.map((api) => (
                <li key={api.id} className="px-4 py-3">
                  <h3 className="font-medium text-slate-900">{api.name}</h3>
                  <ul className="mt-1 list-disc pl-5">
                    {api.scopes.map((s) => (
                      <li key={s.name}>{s.description || <span className="font-mono">{s.name}</span>}</li>
                    ))}
                  </ul>
                </li>
              ))}
            </ul>
          </section>
        )}
        {decisionError && (
          <p role="alert" className="text-sm text-red-600">
            {decisionError}
          </p>
        )}
        <div className="flex gap-3">
          <button type="button" className={primary} disabled={deciding} onClick={() => decide("allow")}>
            許可する
          </button>
          <button type="button" className={secondary} disabled={deciding} onClick={() => decide("refuse")}>
            許可しない
          </button>
        </div>
      </section>
    </Page>
  );
}

function Page(props: { children?: React.ReactNode }) {
  return (
    <div className="mx-auto max-w-xl px-5 py-10">
      <h1 className="text-2xl font-bold text-slate-900">アプリに渡すものの確認</h1>
      <div className="mt-5">{props.children}</div>
    </div>
  );
}
