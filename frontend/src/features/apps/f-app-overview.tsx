import { Link } from "react-router";
import F_AppApprovals_OfApp from "@/features/app-approvals/f-app-approval";
import { useSWRAppGrants } from "@/features/grants/requests";
import { useSWRSSO } from "@/features/sso/requests";
import { useSWRSystemUsersOfApp } from "@/features/system-users/requests";
import { UI_Card_Section } from "@/ui/card";
import { TAppAbilities } from "./abilities";
import F_Apps_Owners from "./f-app-owners";
import { TApp } from "./types";

type TStep = { done: boolean; label: string; to: string };

// What the app is used for decides what it needs: each use lists its steps, and which are done.
export default function F_Apps_Overview(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const base = `/apps/${encodeURIComponent(app.id)}`;
  const grants = useSWRAppGrants(app.id).data ?? [];
  const systemUsers = useSWRSystemUsersOfApp(app.id).data ?? [];
  const granted = (mode: string) => grants.some((g) => g.mode === mode && g.status === "approved");
  const sso = useSWRSSO(app.id).data;
  const usableSecret = (s: { active: boolean; expires_at: string }) => s.active && new Date(s.expires_at) > new Date();

  const uses: { title: string; detail: string; steps: TStep[] }[] = [
    // Not while the server serves no SSO (OIDC_ENABLED=false), nor before it is known.
    ...(sso === undefined || sso === "off"
      ? []
      : [
          {
            title: "認証アプリで人をサインインさせる（SSO）",
            detail: "OpenID Connect で、社内の人をこのアプリにサインインさせます。管理者の承認は要りません。",
            steps: [
              { done: sso !== null, label: "SSO を設定する", to: `${base}/sso` },
              ...(sso?.client_type === "public"
                ? []
                : [{ done: !!sso?.client_secrets.some(usableSecret), label: "client_secret を発行する", to: `${base}/sso` }]),
            ],
          },
        ]),
    {
      title: "サインインした人の代わりに、ほかのアプリの API を呼ぶ",
      detail: "サインインした人の権限で呼びます。API の持ち主の許可が要ります。",
      steps: [
        { done: granted("delegated"), label: "スコープを申し込む（人の代わり）", to: `${base}/grants` },
      ],
    },
    {
      title: "人がいないところで動く（システムユーザー）",
      detail: "バッチなどが、このアプリとして API を呼びます。管理者の承認が要ります。",
      steps: [
        { done: app.approval !== null, label: "管理者に承認してもらう", to: base },
        { done: systemUsers.length > 0, label: "システムユーザーを作る", to: `${base}/system-users` },
        { done: granted("system_user"), label: "スコープを申し込む（システムユーザー）", to: `${base}/grants` },
      ],
    },
  ];

  return (
    <div className="flex flex-col gap-5">
      <UI_Card_Section title="使い方ごとの準備" description="使うものだけ準備します。">
        <ul className="flex flex-col divide-y divide-slate-100">
          {uses.map((u) => (
            <li key={u.title} className="flex flex-wrap items-start justify-between gap-3 py-3">
              <div className="min-w-0">
                <p className="text-sm font-medium text-slate-900">{u.title}</p>
                <p className="mt-0.5 text-xs text-slate-500">{u.detail}</p>
              </div>
              <ol className="flex flex-wrap items-center gap-2">
                {u.steps.map((s, i) => (
                  <li key={s.label} className="flex items-center gap-2 text-xs">
                    {i > 0 && <span className="text-slate-300">→</span>}
                    {s.done ? (
                      <span className="rounded-full bg-emerald-100 px-2.5 py-1 text-emerald-800">✓ {s.label}</span>
                    ) : (
                      <Link to={s.to} className="rounded-full border border-slate-300 bg-white px-2.5 py-1 text-slate-700 hover:bg-slate-50">
                        {s.label}
                      </Link>
                    )}
                  </li>
                ))}
              </ol>
            </li>
          ))}
        </ul>
      </UI_Card_Section>
      <div className="grid gap-5 lg:grid-cols-2">
        <UI_Card_Section title="持ち主">
          <F_Apps_Owners app={app} abilities={abilities} />
        </UI_Card_Section>
        <UI_Card_Section title="承認" description="人がいないところで動かすときと、ほかのアプリから呼ばれて、さらに次の API を呼ぶときに要ります。">
          <F_AppApprovals_OfApp app={app} abilities={abilities} />
        </UI_Card_Section>
      </div>
    </div>
  );
}
