import { useState } from "react";
import { Link } from "react-router";
import { useSWRApis } from "@/features/apis/requests";
import F_Grants_OfApi from "@/features/grants/f-grants-of-api";
import F_Grants_OfApp from "@/features/grants/f-grants-of-app";
import { useSWRApiGrants, useSWRAppGrants } from "@/features/grants/requests";
import F_SSO_OfApp from "@/features/sso/f-sso-of-app";
import { useSWRSSO } from "@/features/sso/requests";
import F_SystemUsers_Detail from "@/features/system-users/f-system-user-detail";
import F_SystemUsers_OfApp from "@/features/system-users/f-system-users-of-app";
import { useSWRSystemUsersOfApp } from "@/features/system-users/requests";
import { UI_Card_Section } from "@/ui/card";
import { UI_Tabs_Links } from "@/ui/tabs";
import { TAppAbilities, useAppAbilities } from "./abilities";
import { F_Apps_StoppedBadge } from "./badges";
import F_Apps_Api from "./f-app-api";
import F_Apps_EditForm from "./f-app-edit-form";
import F_Apps_Overview from "./f-app-overview";
import { F_Apps_StopButton, F_Apps_StoppedNotice } from "./f-app-stop";
import F_Apps_Error from "./f-apps-error";
import { useSWRApp } from "./requests";
import { TApp } from "./types";

export type TAppTab = "overview" | "sso" | "system-users" | "grants" | "api";

export default function F_Apps_Detail(props: { id: string; tab: TAppTab; systemUserId: string | null }) {
  const { data: app, error } = useSWRApp(props.id);

  if (error) return <F_Apps_Error error={error} />;
  if (!app) return <></>;
  return <Loaded app={app} tab={props.tab} systemUserId={props.systemUserId} />;
}

function Loaded(props: { app: TApp; tab: TAppTab; systemUserId: string | null }) {
  const { app, tab } = props;
  const abilities = useAppAbilities(app);
  const [editing, setEditing] = useState(false);
  const base = `/apps/${encodeURIComponent(app.id)}`;
  const systemUsers = useSWRSystemUsersOfApp(app.id);
  const grants = useSWRAppGrants(app.id);
  const api = useSWRApis().data?.find((a) => a.app_id === app.id);
  // The tab is there once the server is known to serve SSO (OIDC_ENABLED).
  const sso = useSWRSSO(app.id).data;
  const ssoServed = sso !== undefined && sso !== "off";

  return (
    <div className="flex flex-col gap-5">
      {editing ? (
        <F_Apps_EditForm app={app} onClose={() => setEditing(false)} />
      ) : (
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <div className="flex items-center gap-2">
              <h1 className="text-2xl font-bold text-slate-900">{app.name}</h1>
              {app.approval ? (
                <span className="rounded bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">承認済み</span>
              ) : (
                <span className="rounded bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">未承認</span>
              )}
              {app.stopped && <F_Apps_StoppedBadge />}
            </div>
            <p className="mt-1 font-mono text-xs text-slate-500">{app.id}</p>
            {app.description && <p className="mt-2 text-sm text-slate-700">{app.description}</p>}
            {app.url && (
              <a
                href={app.url}
                target="_blank"
                rel="noreferrer"
                className="mt-1 inline-block break-all text-sm text-sky-700 hover:underline"
              >
                {app.url}
              </a>
            )}
          </div>
          <div className="flex flex-wrap gap-2">
            {abilities.owns && (
              <button
                type="button"
                className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
                onClick={() => setEditing(true)}
              >
                名前・説明・URL を変える
              </button>
            )}
            {abilities.admin && (
              <Link
                to={`/admin/audit-events?app_id=${encodeURIComponent(app.id)}`}
                className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
              >
                このアプリの記録を見る
              </Link>
            )}
            {abilities.admin && !app.stopped && <F_Apps_StopButton app={app} />}
          </div>
        </div>
      )}

      <F_Apps_StoppedNotice app={app} abilities={abilities} />

      <UI_Tabs_Links
        label="アプリのメニュー"
        tabs={[
          { to: base, label: "概要", current: tab === "overview" },
          ...(ssoServed || tab === "sso" ? [{ to: `${base}/sso`, label: "SSO", current: tab === "sso" }] : []),
          { to: `${base}/system-users`, label: "システムユーザー", count: systemUsers.data?.length, current: tab === "system-users" },
          { to: `${base}/grants`, label: "使う API", count: grants.data?.length, current: tab === "grants" },
          { to: `${base}/api`, label: "公開する API", current: tab === "api" },
        ]}
      />

      {tab === "overview" && <F_Apps_Overview app={app} abilities={abilities} />}
      {tab === "sso" && <F_SSO_OfApp app={app} abilities={abilities} />}
      {tab === "system-users" &&
        (props.systemUserId ? (
          <F_SystemUsers_Detail id={props.systemUserId} back={{ to: `${base}/system-users`, label: "システムユーザーの一覧" }} />
        ) : (
          <section aria-label="システムユーザー">
            <F_SystemUsers_OfApp app={app} abilities={abilities} />
          </section>
        ))}
      {tab === "grants" && (
        <section aria-label="使う API">
          <F_Grants_OfApp appId={app.id} approved={app.approval !== null} owns={abilities.owns} />
        </section>
      )}
      {tab === "api" && <PublishedApi app={app} abilities={abilities} apiId={api?.id ?? null} />}
    </div>
  );
}

function PublishedApi(props: { app: TApp; abilities: TAppAbilities; apiId: string | null }) {
  return (
    <div className="flex flex-col gap-5">
      <UI_Card_Section title="API">
        <F_Apps_Api app={props.app} abilities={props.abilities} />
      </UI_Card_Section>
      {props.apiId && props.abilities.owns && <Requests apiId={props.apiId} />}
    </div>
  );
}

function Requests(props: { apiId: string }) {
  const pending = useSWRApiGrants(props.apiId).data?.filter((g) => g.status === "requested").length ?? 0;
  return (
    <UI_Card_Section
      title="ほかのアプリからの申し込み"
      description={pending > 0 ? `まだ決めていない申し込みが ${pending} 件あります。` : undefined}
    >
      <F_Grants_OfApi apiId={props.apiId} />
    </UI_Card_Section>
  );
}
