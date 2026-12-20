import { useState } from "react";
import { useSWRApis } from "@/features/apis/requests";
import F_AppApprovals_OfApp from "@/features/app-approvals/f-app-approval";
import F_Grants_OfApi from "@/features/grants/f-grants-of-api";
import F_Grants_OfApp from "@/features/grants/f-grants-of-app";
import F_SystemUsers_OfApp from "@/features/system-users/f-system-users-of-app";
import { UI_Card_Section } from "@/ui/card";
import { useAppAbilities } from "./abilities";
import F_Apps_Api from "./f-app-api";
import F_Apps_EditForm from "./f-app-edit-form";
import F_Apps_Owners from "./f-app-owners";
import F_Apps_Error from "./f-apps-error";
import { useSWRApp } from "./requests";
import { TApp } from "./types";

const displayTime = (at: string) => new Date(at).toLocaleString();

export default function F_Apps_Detail(props: { id: string }) {
  const { data: app, error } = useSWRApp(props.id);

  if (error) return <F_Apps_Error error={error} />;
  if (!app) return <></>;
  return <Loaded app={app} />;
}

function Loaded({ app }: { app: TApp }) {
  const abilities = useAppAbilities(app);
  const [editing, setEditing] = useState(false);

  return (
    <div className="flex flex-col gap-5">
      {editing ? (
        <F_Apps_EditForm app={app} onClose={() => setEditing(false)} />
      ) : (
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-slate-900">{app.name}</h1>
            <dl className="mt-1 flex flex-wrap gap-x-5 gap-y-1 text-xs text-slate-500">
              <div className="flex gap-1">
                <dt>ID</dt>
                <dd className="font-mono">{app.id}</dd>
              </div>
              <div className="flex gap-1">
                <dt>作成</dt>
                <dd>{displayTime(app.created_at)}</dd>
              </div>
              <div className="flex gap-1">
                <dt>更新</dt>
                <dd>{displayTime(app.updated_at)}</dd>
              </div>
            </dl>
            {app.description && <p className="mt-3 text-sm text-slate-700">{app.description}</p>}
          </div>
          {abilities.owns && (
            <button
              type="button"
              className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
              onClick={() => setEditing(true)}
            >
              変える
            </button>
          )}
        </div>
      )}

      <div className="grid gap-5 lg:grid-cols-[1fr_2fr]">
        <UI_Card_Section
          title="持ち主"
          description="アプリと API を変えられる人です。有効な持ち主がいなくなるようには外せません。"
        >
          <F_Apps_Owners app={app} abilities={abilities} />
        </UI_Card_Section>

        <UI_Card_Section
          title="API"
          description="このアプリがトークンを受けて動く API です。識別子がトークンの宛先（aud）、スコープがほかのアプリに許す範囲になります。1 つのアプリに 1 つです。"
        >
          <F_Apps_Api app={app} abilities={abilities} />
        </UI_Card_Section>
      </div>

      <UI_Card_Section
        title="承認"
        description="管理者が、このアプリと、その鍵を認めたかどうかです。"
      >
        <F_AppApprovals_OfApp app={app} abilities={abilities} />
      </UI_Card_Section>

      <UI_Card_Section
        title="システムユーザー"
        description="人がいないところで、このアプリとして動く利用者です。作れるのは、承認されたアプリの持ち主です。まだトークンは取れません。"
      >
        <F_SystemUsers_OfApp app={app} abilities={abilities} />
      </UI_Card_Section>

      <UI_Card_Section
        title="使う API"
        description="このアプリが呼ぶ、ほかのアプリの API のスコープです。申し込んで、許されたものだけを使えます。"
      >
        <F_Grants_OfApp appId={app.id} owns={abilities.owns} />
      </UI_Card_Section>

      {abilities.owns && <ApiRequests appId={app.id} />}
    </div>
  );
}

// The requests for the app's API, which its owners decide on.
function ApiRequests(props: { appId: string }) {
  const { data: apis } = useSWRApis();
  const api = apis?.find((a) => a.app_id === props.appId);
  if (!api) return <></>;
  return (
    <UI_Card_Section
      title="API を使うアプリ"
      description="この API のスコープを使いたい、ほかのアプリの申し込みです。許すと、そのアプリはスコープを使えます。"
    >
      <F_Grants_OfApi apiId={api.id} />
    </UI_Card_Section>
  );
}
