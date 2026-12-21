import { useState } from "react";
import { UI_Dialog } from "@/ui/dialog";
import { useSystemUserChange } from "./change";
import { changeSystemUser, useSWRAssignableScopes } from "./requests";
import { TSystemUser } from "./types";

const key = (apiId: string, scope: string) => `${apiId} ${scope}`;

// The scopes given to a system user (ADR-026 §8): its managers choose them among those the app may use for system users.
export default function F_SystemUsers_Scopes(props: { systemUser: TSystemUser; manages: boolean }) {
  const { systemUser: s } = props;
  const [assigning, setAssigning] = useState(false);

  return (
    <div className="flex flex-col gap-3">
      {s.scopes.length === 0 ? (
        <p className="rounded-md border border-dashed border-slate-300 p-4 text-center text-sm text-slate-500">
          割り当てたスコープはありません。トークンを取っても、何も呼べません。
        </p>
      ) : (
        <table aria-label={`${s.name} のスコープ`} className="w-full text-left text-sm">
          <thead className="text-xs text-slate-500">
            <tr>
              <th className="py-1.5 font-normal">API</th>
              <th className="py-1.5 font-normal">スコープ</th>
              <th className="py-1.5 font-normal">状態</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {s.scopes.map((x) => (
              <tr key={key(x.api.id, x.scope)}>
                <td className="py-2 text-slate-700">{x.api.name}</td>
                <td className="py-2 font-mono text-xs">{x.scope}</td>
                <td className="py-2">
                  {x.in_effect ? (
                    <span className="rounded bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">使える</span>
                  ) : (
                    <span className="whitespace-nowrap rounded bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">
                      止まっている（アプリへの許可がない）
                    </span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {props.manages && (
        <div>
          <button
            type="button"
            className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
            onClick={() => setAssigning(true)}
          >
            スコープを選ぶ
          </button>
        </div>
      )}
      <UI_Dialog title="スコープを選ぶ" open={assigning} onClose={() => setAssigning(false)}>
        <ScopesForm systemUser={s} onClose={() => setAssigning(false)} />
      </UI_Dialog>
    </div>
  );
}

// Replaces the scopes at once. A scope given before stays offered while the app may not use it, so that saving keeps it.
function ScopesForm(props: { systemUser: TSystemUser; onClose: () => void }) {
  const { systemUser: s } = props;
  const { data: assignable } = useSWRAssignableScopes(s.id);
  const { run, error, sending } = useSystemUserChange();
  const [version] = useState(s.version);
  const [chosen, setChosen] = useState(() => new Set(s.scopes.map((x) => key(x.api.id, x.scope))));

  const offered = [
    ...(assignable ?? []).map((a) => ({ ...a, in_effect: true })),
    ...s.scopes
      .filter((x) => !(assignable ?? []).some((a) => a.api.id === x.api.id && a.scope === x.scope))
      .map((x) => ({ api: x.api, scope: x.scope, description: "", in_effect: false })),
  ];
  const apis = [...new Map(offered.map((o) => [o.api.id, o.api.name])).entries()];
  const toggle = (k: string) =>
    setChosen((now) => {
      const next = new Set(now);
      if (!next.delete(k)) next.add(k);
      return next;
    });
  const save = async () => {
    const scopes = offered.filter((o) => chosen.has(key(o.api.id, o.scope))).map((o) => ({ api_id: o.api.id, scope: o.scope }));
    if (await run(() => changeSystemUser(s.id, { version, scopes }))) props.onClose();
  };

  return (
    <form
      aria-label={`${s.name} のスコープを選ぶ`}
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        void save();
      }}
    >
      <p className="text-xs text-slate-500">アプリがシステムユーザーとして使ってよいスコープ（使う API で許されたもの）から選びます。</p>
      {assignable && offered.length === 0 && (
        <p className="rounded-md border border-dashed border-slate-300 p-4 text-center text-sm text-slate-500">
          選べるスコープはありません。アプリの持ち主が、「使う API」でシステムユーザー用のスコープを申し込みます。
        </p>
      )}
      {apis.map(([apiId, apiName]) => (
        <fieldset key={apiId} className="flex flex-col gap-1">
          <legend className="mb-1 text-sm font-medium text-slate-700">{apiName}</legend>
          {offered
            .filter((o) => o.api.id === apiId)
            .map((o) => (
              <label key={o.scope} className="flex items-start gap-2 rounded px-2 py-1.5 text-sm hover:bg-slate-50">
                <input
                  type="checkbox"
                  className="mt-0.5"
                  checked={chosen.has(key(apiId, o.scope))}
                  onChange={() => toggle(key(apiId, o.scope))}
                />
                <span>
                  <span className="font-mono text-xs">{o.scope}</span>
                  {o.description && <span className="ml-2 text-xs text-slate-500">{o.description}</span>}
                  {!o.in_effect && <span className="ml-2 text-xs text-amber-700">アプリへの許可がない</span>}
                </span>
              </label>
            ))}
        </fieldset>
      ))}
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button
          type="button"
          onClick={props.onClose}
          className="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-100"
        >
          やめる
        </button>
        <button
          type="submit"
          disabled={sending || !assignable}
          className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          保存する
        </button>
      </div>
    </form>
  );
}
