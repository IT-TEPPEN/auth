import { TFilter, TServerSideQuery } from "@teppen/react-ui";
import { TAuditEventParams } from "./types";

type Converted = { params: TAuditEventParams } | { problem: string };

// The table's conditions as the API's parameters, or why the API cannot take them. The API ANDs
// one value per parameter and has no keyword search.
export function queryToParams(query: TServerSideQuery): Converted {
  if (query.filterMode === "or" && query.filters.length > 1) {
    return { problem: "監査ログは「どれか満たす」で絞り込めません。「すべて満たす」に戻してください。" };
  }
  const params: TAuditEventParams = {};
  for (const f of query.filters) {
    const name = paramName(f);
    if (!name) return { problem: "この条件では絞り込めません。" };
    if (params[name] !== undefined) return { problem: "同じ項目の条件は 1 つまでです。" };
    const value = single(f.value);
    if (value === undefined) return { problem: `${choiceLabels[name]}は 1 つだけ選んでください。` };
    if (value) params[name] = value;
  }
  return { params };
}

const eqNames: (keyof TAuditEventParams)[] = ["actor_id", "action", "target_id"];
const choiceLabels: Partial<Record<keyof TAuditEventParams, string>> = {
  actor_type: "誰が（種類）",
  target_type: "対象（種類）",
  result: "結果",
};
const choiceNames = Object.keys(choiceLabels) as (keyof TAuditEventParams)[];

function paramName(f: TFilter): keyof TAuditEventParams | undefined {
  if (f.key === "occurred_at") return f.operator === "gte" ? "from" : f.operator === "lt" ? "to" : undefined;
  if (f.operator === "eq") return eqNames.find((n) => n === f.key);
  if (f.operator === "in") return choiceNames.find((n) => n === f.key);
  return undefined;
}

// undefined: more than one value, which the API cannot take.
function single(v: TFilter["value"]): string | undefined {
  if (Array.isArray(v)) return v.length > 1 ? undefined : (v[0] ?? "");
  if (v instanceof Date) return v.toISOString();
  return v === undefined ? "" : String(v).trim();
}
