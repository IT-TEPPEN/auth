import { useState } from "react";
import F_Apis_TokenGrantReceiver from "@/features/apis/f-token-grant-receiver";
import { grantPolicyLabel } from "@/features/apis/labels";
import { changeApi, createApi, useSWRApis } from "@/features/apis/requests";
import { TApi } from "@/features/apis/types";
import { TAppAbilities } from "./abilities";
import F_Apps_ApiForm from "./f-api-form";
import F_Apps_Error from "./f-apps-error";
import { TApp } from "./types";

// The API of the app, if it has one (ADR-026 §1). The identifier is issued by the server.
export default function F_Apps_Api(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const { data: apis, error, mutate } = useSWRApis();
  // The API as the user started changing it: the list is refreshed while they type, and saving on
  // the refreshed version would overwrite a change they have not seen. "new" while creating it.
  const [editing, setEditing] = useState<TApi | "new" | null>(null);

  if (error) return <F_Apps_Error error={error} />;
  if (!apis) return <></>;
  const api = apis.find((a) => a.app_id === app.id);
  const shown = (saved: TApi) => {
    mutate([...apis.filter((a) => a.id !== saved.id), saved], { revalidate: false });
    setEditing(null);
  };

  if (!api) {
    if (!abilities.owns) return <p className="text-sm text-slate-500">API はありません。</p>;
    return editing === "new" ? (
      <F_Apps_ApiForm
        label="API の作成"
        submitLabel="作成する"
        initial={{ name: app.name, description: "", scopes: [] }}
        send={(values) => createApi({ ...values, app_id: app.id })}
        onSaved={shown}
        onCancel={() => setEditing(null)}
      />
    ) : (
      <div className="flex flex-col items-start gap-3">
        <p className="text-sm text-slate-500">
          API はまだありません。ほかのアプリから呼ばれるアプリは、API を作ってスコープを決めます。
        </p>
        <button
          type="button"
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
          onClick={() => setEditing("new")}
        >
          API を作る
        </button>
      </div>
    );
  }

  if (editing !== null && editing !== "new") {
    return (
      <F_Apps_ApiForm
        label="API の変更"
        submitLabel="保存する"
        initial={{ name: editing.name, description: editing.description, scopes: editing.scopes }}
        send={(values) => changeApi(editing.id, { ...values, version: editing.version })}
        onSaved={shown}
        onCancel={() => setEditing(null)}
      />
    );
  }
  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-start justify-between gap-4">
        <dl className="flex min-w-0 flex-col gap-2 text-sm">
          <div>
            <dt className="text-xs text-slate-500">識別子（トークンの aud）</dt>
            <dd className="break-all font-mono">{api.identifier}</dd>
          </div>
          <div>
            <dt className="text-xs text-slate-500">名前</dt>
            <dd>{api.name}</dd>
          </div>
          {api.description && (
            <div>
              <dt className="text-xs text-slate-500">説明</dt>
              <dd>{api.description}</dd>
            </div>
          )}
        </dl>
        {abilities.owns && (
          <button
            type="button"
            className="shrink-0 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
            onClick={() => setEditing(api)}
          >
            API を変える
          </button>
        )}
      </div>
      {api.scopes.length === 0 ? (
        <p className="text-sm text-slate-500">スコープはまだありません。</p>
      ) : (
        <table aria-label="スコープ" className="w-full text-left text-sm">
          <thead className="text-xs text-slate-500">
            <tr>
              <th className="py-1 font-normal">スコープ</th>
              <th className="py-1 font-normal">説明</th>
              <th className="py-1 font-normal">許し方</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {api.scopes.map((s) => (
              <tr key={s.name}>
                <td className="py-1.5 pr-4 font-mono">{s.name}</td>
                <td className="py-1.5">{s.description}</td>
                <td className="whitespace-nowrap py-1.5">{grantPolicyLabel[s.grant_policy]}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {api.token_grant_receiver !== undefined && (
        <F_Apis_TokenGrantReceiver api={api} receiver={api.token_grant_receiver} admin={abilities.admin} onChanged={() => mutate()} />
      )}
    </div>
  );
}
