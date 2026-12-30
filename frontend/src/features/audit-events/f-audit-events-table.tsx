import { useMemo, useState } from "react";
import { ServerSideTable, TServerSideColumn } from "@teppen/react-ui";
import { useSWRApps } from "@/features/apps/requests";
import { TApp } from "@/features/apps/types";
import { describeApiError } from "@/features/common/api-error";
import { actorText, actorTypeLabels, appIdOf, resultLabels, targetText, targetTypes } from "./labels";
import { queryToParams } from "./query";
import { downloadAuditEventsCsv, useSWRAuditEvents } from "./requests";
import { TAuditEvent, TAuditEventParams } from "./types";

type TRow = Omit<TAuditEvent, "occurred_at"> & { occurred_at: Date; actor: string; target: string; app_id: string };

const options = (labels: Record<string, string>) => Object.entries(labels).map(([value, label]) => ({ value, label }));

// Only the conditions the API takes are offered: the period as from (以降) and to (より前), one value
// for each other column, and only AND.
const colsWith = (apps: TApp[]): TServerSideColumn<TRow>[] => [
  {
    key: "occurred_at",
    type: "datetime",
    label: "日時",
    render: (d) => d.toLocaleString(),
    filterOperators: ["gte", "lt"],
  },
  { key: "actor", type: "string", label: "誰が" },
  { key: "actor_type", type: "select", label: "誰が（種類）", options: options(actorTypeLabels), filterOperators: ["eq"] },
  { key: "actor_id", type: "string", label: "誰が（ID）", filterOperators: ["eq"] },
  {
    key: "action",
    type: "string",
    label: "操作",
    render: (v) => <span className="font-mono">{v}</span>,
    filterOperators: ["eq"],
  },
  { key: "target", type: "string", label: "対象" },
  {
    key: "target_type",
    type: "select",
    label: "対象（種類）",
    options: targetTypes.map((t) => ({ value: t, label: t })),
    filterOperators: ["eq"],
  },
  { key: "target_id", type: "string", label: "対象（ID）", filterOperators: ["eq"] },
  {
    key: "result",
    type: "select",
    label: "結果",
    options: options(resultLabels),
    render: (v, row) => `${resultLabels[v as TAuditEvent["result"]] ?? v}${row.reason ? `（${row.reason}）` : ""}`,
    filterOperators: ["eq"],
  },
  {
    key: "app_id",
    type: "select",
    label: "アプリ",
    options: apps.map((a) => ({ value: a.id, label: a.name })),
    filterOperators: ["eq"],
  },
  { key: "ip", type: "string", label: "IP" },
];

const initialCondition = {
  hiddenColumns: ["actor_type", "actor_id", "target_type", "target_id", "app_id"],
  columnWidths: { occurred_at: 200, actor: 240, action: 190, target: 220, app_id: 160, result: 180, ip: 120 },
};

function Detail(props: { row: TRow }) {
  const r = props.row;
  const item = (label: string, value: string | null) => (
    <>
      <dt className="text-slate-500">{label}</dt>
      <dd className="break-all">{value || "—"}</dd>
    </>
  );
  return (
    <div className="space-y-2 py-2 text-sm">
      <dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1">
        {item("記録の ID", String(r.id))}
        {item("ブラウザなど", r.user_agent)}
        {item("リクエスト ID", r.request_id)}
        {item("トレース ID", r.trace_id)}
      </dl>
      {Object.keys(r.details).length > 0 && (
        <pre className="whitespace-pre-wrap rounded bg-slate-50 p-2 text-xs">{JSON.stringify(r.details, null, 2)}</pre>
      )}
    </div>
  );
}

// appId is the app to show the events of at first, or null.
export default function F_AuditEvents_Table(props: { appId: string | null }) {
  const { data: apps, error } = useSWRApps();
  // The apps' names are known once, before the table takes its first condition.
  if (!apps && !error) return <></>;
  return <Loaded key={props.appId} appId={props.appId} apps={apps ?? []} />;
}

function Loaded(props: { appId: string | null; apps: TApp[] }) {
  const { appId, apps } = props;
  const cols = useMemo(() => colsWith(apps), [apps]);
  const [params, setParams] = useState<TAuditEventParams | null>(null);
  const [problem, setProblem] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);
  const { data, error, size, setSize, isValidating } = useSWRAuditEvents(params);

  const rows: TRow[] = (data ?? []).flatMap((page) =>
    page.items.map((e) => ({ ...e, occurred_at: new Date(e.occurred_at), actor: actorText(e), target: targetText(e), app_id: appIdOf(e) }))
  );
  const message = problem ?? (error ? describeApiError(error).message : null);

  return (
    <>
      {message && (
        <p role="alert" className="mb-3 text-red-600">
          {message}
        </p>
      )}
      <ServerSideTable
        rows={rows}
        cols={cols}
        initialCondition={{
          ...initialCondition,
          ...(appId && { filters: [{ key: "app_id", operator: "eq", value: appId }] }),
        }}
        columnSelector
        filterModes={["and"]}
        onQueryChange={(query) => {
          const converted = queryToParams(query);
          if ("problem" in converted) {
            setProblem(converted.problem);
            setParams(null);
          } else {
            setProblem(null);
            setParams(converted.params);
          }
        }}
        loading={params !== null && !data && !error}
        hasMore={data?.[data.length - 1]?.next_cursor != null}
        loadingMore={isValidating && size > (data?.length ?? 0)}
        onLoadMore={() => setSize(size + 1)}
        renderRowDetail={(row) => <Detail row={row} />}
        onClickRow={(_row, detail) => detail.toggle()}
        noDataMessage="条件に合う記録はありません。"
        toolbarEnd={
          <button
            type="button"
            className="whitespace-nowrap rounded-md border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
            disabled={exporting || params === null}
            onClick={() => {
              if (!params) return;
              setExporting(true);
              downloadAuditEventsCsv(params)
                .catch((err: Error) => alert(err.message))
                .finally(() => setExporting(false));
            }}
          >
            CSV で書き出す
          </button>
        }
      />
    </>
  );
}
