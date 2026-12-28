import { Table } from "@teppen/react-ui";
import { Link } from "react-router";
import { useSWRApis } from "@/features/apis/requests";
import { TApi, TGrantPolicy } from "@/features/apis/types";
import { describeApiError } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { useSWRApps } from "./requests";

const displayDate = (at: string) => new Date(at).toLocaleDateString();
const scopesOf = (api: TApi, policy: TGrantPolicy) =>
  api.scopes
    .filter((s) => s.grant_policy === policy)
    .map((s) => s.name)
    .join(" ");

// Every app with its owners and its API, and the auth app's own API, which belongs to no app
// (ADR-026 §1). Read-only: an app opens on the apps screen, where an admin changes it.
export default function F_Apps_AdminTable() {
  const apps = useSWRApps();
  const apis = useSWRApis();
  const accountLabel = useAccountLabel((apps.data ?? []).flatMap((app) => app.owners));

  const error = apps.error ?? apis.error;
  if (error) {
    return (
      <p role="alert" className="text-red-600">
        {describeApiError(error).message}
      </p>
    );
  }
  if (!apps.data || !apis.data) return <></>;

  // The auth app's own APIs belong to no app.
  const selfApis = apis.data.filter((a) => a.built_in);
  const rows = [
    ...apps.data.map((app) => {
      const api = apis.data!.find((a) => a.app_id === app.id);
      return {
        id: app.id,
        name: app.name,
        approval: app.stopped ? "停止中" : app.approval ? "承認済み" : "未承認",
        owners: app.owners.map(accountLabel).join("\n"),
        identifier: api?.identifier ?? "",
        scopes: api?.scopes.map((s) => s.name).join(" ") ?? "",
        onRequest: api ? scopesOf(api, "on_request") : "",
        onRequestByApprovedApp: api ? scopesOf(api, "on_request_by_approved_app") : "",
        created: displayDate(app.created_at),
      };
    }),
    ...selfApis.map((self) => ({
      id: self.id,
      name: `${self.name}（認証アプリ自身）`,
      approval: "",
      owners: "",
      identifier: self.identifier,
      scopes: self.scopes.map((s) => s.name).join(" "),
      onRequest: scopesOf(self, "on_request"),
      onRequestByApprovedApp: scopesOf(self, "on_request_by_approved_app"),
      created: "",
    })),
  ];

  return (
    <Table
      pagination="auto"
      maxWidth="90vw"
      rows={rows}
      cols={[
        {
          key: "name",
          label: "アプリ",
          type: "string",
          initialWidth: 160,
          render: (v, row) =>
            selfApis.some((a) => a.id === row.id) ? v : (
              <Link to={`/apps/${row.id}`} className="text-sky-700 hover:underline">
                {v}
              </Link>
            ),
        },
        {
          key: "approval",
          label: "承認",
          type: "string",
          initialWidth: 90,
          render: (v) => <span className={v === "停止中" ? "text-red-700" : v === "承認済み" ? "text-emerald-700" : "text-slate-400"}>{v}</span>,
        },
        { key: "owners", label: "持ち主", type: "string", initialWidth: 300, render: (v) => <span className="whitespace-pre-line">{v}</span> },
        {
          key: "identifier",
          label: "API の識別子（aud）",
          type: "string",
          initialWidth: 300,
          render: (v) => (v ? <span className="break-all font-mono">{v}</span> : <span className="text-slate-400">API なし</span>),
        },
        { key: "scopes", label: "スコープ", type: "string", initialWidth: 220, render: (v) => <span className="font-mono">{v}</span> },
        { key: "onRequest", label: "申し込むと許すスコープ", type: "string", initialWidth: 220, render: (v) => <span className="font-mono">{v}</span> },
        {
          key: "onRequestByApprovedApp",
          label: "承認したアプリには申し込むと許すスコープ",
          type: "string",
          initialWidth: 220,
          render: (v) => <span className="font-mono">{v}</span>,
        },
        { key: "created", label: "作成", type: "string", initialWidth: 110 },
      ]}
    />
  );
}
