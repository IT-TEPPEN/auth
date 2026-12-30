import { useState } from "react";
import { Link } from "react-router";
import { useSWRApis } from "@/features/apis/requests";
import { grantPolicyLabel } from "@/features/apis/labels";
import { TApi, TApiScope } from "@/features/apis/types";
import { describeApiError } from "@/features/common/api-error";
import { UI_Dialog } from "@/ui/dialog";
import { useGrantAction } from "./action";
import { modeLabel } from "./labels";
import { F_Grants_StatusBadge } from "./status-badge";
import { requestGrant, revokeGrant, useSWRAppGrants } from "./requests";
import { TGrant, TGrantMode } from "./types";

const smallButton = "whitespace-nowrap text-xs hover:underline disabled:opacity-50";
// Who approves, by the grant policy of the scope (ADR-026 §4).
const approver = (api: TApi, scope: TApiScope) =>
  scope.grant_policy !== "after_approval" ? grantPolicyLabel[scope.grant_policy] : api.built_in ? "管理者が許す" : "持ち主が許す";
const scopeLabel = (api: TApi, scope: TApiScope) =>
  `${scope.description ? `${scope.name}：${scope.description}` : scope.name}（${approver(api, scope)}）`;
const apiLabel = (api: TApi | undefined) => (api ? (api.built_in ? `${api.name}（認証アプリ自身）` : api.name) : "（消えた API）");

// The scopes of other apps' APIs the app uses or asked for (ADR-026 §3). Owners ask and revoke.
export default function F_Grants_OfApp(props: { appId: string; approved: boolean; owns: boolean }) {
  const { appId, approved, owns } = props;
  const grants = useSWRAppGrants(appId);
  const apis = useSWRApis();
  const { run, error, sending } = useGrantAction(grants.mutate);
  const [requesting, setRequesting] = useState(false);

  const loadError = grants.error ?? apis.error;
  if (loadError) {
    return (
      <p role="alert" className="text-sm text-red-600">
        {describeApiError(loadError).message}
      </p>
    );
  }
  if (!grants.data || !apis.data) return <></>;
  const apiOf = (id: string) => apis.data!.find((a) => a.id === id);
  const others = apis.data.filter((a) => a.app_id !== appId);

  // Granted, but refused until an administrator approves the app (ADR-010 §2.1, ADR-026 §8).
  const granted = (mode: TGrantMode) => grants.data!.some((g) => g.mode === mode && g.status === "approved");
  const waiting = approved
    ? []
    : [
        ...(granted("delegated") && apis.data.some((a) => a.app_id === appId) ? ["ほかのアプリから呼ばれたときに、続けてこれらの API を呼ぶこと"] : []),
        ...(granted("system_user") ? ["システムユーザーで呼ぶこと"] : []),
      ];

  const revoke = (g: TGrant) => {
    const what = g.status === "approved" ? "許可" : "申し込み";
    if (confirm(`${apiLabel(apiOf(g.api_id))} の ${g.scope}（${modeLabel[g.mode]}）の${what}を取り消しますか。`))
      run(() => revokeGrant(g.id));
  };

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-slate-600">このアプリが呼ぶ、ほかのアプリの API のスコープです。許されたものだけを使えます。</p>
        {owns && (
          <button
            type="button"
            className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700"
            onClick={() => setRequesting(true)}
          >
            スコープを申し込む
          </button>
        )}
      </div>
      {waiting.length > 0 && (
        <div role="note" className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">
          <p>
            次のことには、許可のほかに、
            <Link to={`/apps/${encodeURIComponent(appId)}`} className="underline">
              管理者の承認
            </Link>
            が要ります。
          </p>
          <ul className="mt-1 list-disc pl-5">
            {waiting.map((w) => (
              <li key={w}>{w}</li>
            ))}
          </ul>
        </div>
      )}
      {grants.data.length === 0 ? (
        <p className="rounded-lg border border-dashed border-slate-300 p-8 text-center text-sm text-slate-500">ほかのアプリの API は、まだ使っていません。</p>
      ) : (
        <table aria-label="使う API" className="w-full text-left text-sm">
          <thead className="text-xs text-slate-500">
            <tr>
              <th className="py-1 font-normal">API</th>
              <th className="py-1 font-normal">スコープ</th>
              <th className="py-1 font-normal">使い方</th>
              <th className="py-1 font-normal">状態</th>
              <th className="py-1 font-normal">
                <span className="sr-only">操作</span>
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {grants.data.map((g) => (
              <tr key={g.id}>
                <td className="py-1.5 pr-3">{apiLabel(apiOf(g.api_id))}</td>
                <td className="py-1.5 pr-3 font-mono">{g.scope}</td>
                <td className="py-1.5 pr-3 whitespace-nowrap">{modeLabel[g.mode]}</td>
                <td className="py-1.5 pr-3">
                  <F_Grants_StatusBadge grant={g} />
                </td>
                <td className="py-1.5">
                  {owns && (
                    <div className="flex justify-end gap-3">
                      {g.status === "rejected" && (
                        <button
                          type="button"
                          className={`${smallButton} text-sky-700`}
                          disabled={sending}
                          aria-label={`${g.scope}（${modeLabel[g.mode]}）を申し込み直す`}
                          onClick={() =>
                            run(() =>
                              requestGrant(appId, {
                                api_id: g.api_id,
                                scope: g.scope,
                                mode: g.mode,
                              }),
                            )
                          }
                        >
                          申し込み直す
                        </button>
                      )}
                      <button
                        type="button"
                        className={`${smallButton} text-red-700`}
                        disabled={sending}
                        aria-label={`${g.scope}（${modeLabel[g.mode]}）を取り消す`}
                        onClick={() => revoke(g)}
                      >
                        取り消す
                      </button>
                    </div>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {error && !requesting && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}

      <UI_Dialog title="スコープを申し込む" open={requesting} onClose={() => setRequesting(false)}>
        {error && (
          <p role="alert" className="mb-3 text-sm text-red-600">
            {error}
          </p>
        )}
        <RequestForm
          apis={others}
          sending={sending}
          send={async (apiId, scope, modes) => {
            const done = await run(async () => {
              // One request a mode; a refusal stops the rest, and the list shows what was sent.
              for (const mode of modes) await requestGrant(appId, { api_id: apiId, scope, mode });
            });
            if (done) setRequesting(false);
          }}
        />
      </UI_Dialog>
    </div>
  );
}

function RequestForm(props: {
  apis: TApi[];
  sending: boolean;
  // Closes the form once the requests are made.
  send: (apiId: string, scope: string, modes: TGrantMode[]) => Promise<void>;
}) {
  const [apiId, setApiId] = useState("");
  const [scope, setScope] = useState("");
  const [modes, setModes] = useState<TGrantMode[]>(["delegated"]);
  const api = props.apis.find((a) => a.id === apiId);

  const toggle = (mode: TGrantMode) => setModes(modes.includes(mode) ? modes.filter((m) => m !== mode) : [...modes, mode]);
  const submit = () => props.send(apiId, scope, modes);

  return (
    <div className="flex flex-col gap-3">
      <p className="text-xs text-slate-500">誰が許すかは、スコープごとに書いてあります。</p>
      <div className="flex flex-wrap gap-2">
        <select
          aria-label="申し込む API"
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
          value={apiId}
          onChange={(e) => {
            setApiId(e.target.value);
            setScope("");
          }}
        >
          <option value="">API を選ぶ</option>
          {props.apis.map((a) => (
            <option key={a.id} value={a.id}>
              {apiLabel(a)}
            </option>
          ))}
        </select>
        <select
          aria-label="申し込むスコープ"
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
          value={scope}
          disabled={!api}
          onChange={(e) => setScope(e.target.value)}
        >
          <option value="">スコープを選ぶ</option>
          {api?.scopes.map((s) => (
            <option key={s.name} value={s.name}>
              {scopeLabel(api, s)}
            </option>
          ))}
        </select>
      </div>
      <div className="flex flex-wrap gap-4 text-sm">
        {(Object.keys(modeLabel) as TGrantMode[]).map((mode) => (
          <label key={mode} className="flex items-center gap-1.5">
            <input type="checkbox" checked={modes.includes(mode)} onChange={() => toggle(mode)} />
            {modeLabel[mode]}
          </label>
        ))}
      </div>
      <p className="text-xs text-slate-500">
        人の代わり：サインインした人のトークンで呼ぶ。システムユーザー：アプリのシステムユーザーで呼ぶ（管理者の承認も要ります）。
      </p>
      <div>
        <button
          type="button"
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50"
          disabled={!api || scope === "" || modes.length === 0 || props.sending}
          onClick={submit}
        >
          申し込む
        </button>
      </div>
    </div>
  );
}
