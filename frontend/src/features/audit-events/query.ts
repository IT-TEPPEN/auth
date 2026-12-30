import { TFilter, TServerSideQuery } from "@teppen/react-ui";
import { TAuditEventParams } from "./types";

// The table's conditions as the API's parameters, or why the API cannot take them. The table offers
// only AND and one value per column, but a column can still be given two conditions.
export function queryToParams(query: TServerSideQuery): { params: TAuditEventParams } | { problem: string } {
  const params: TAuditEventParams = {};
  for (const f of query.filters) {
    const name = paramName(f);
    if (!name) return { problem: "この条件では絞り込めません。" };
    if (params[name] !== undefined) return { problem: "同じ項目の条件は 1 つまでです。" };
    const v = f.value;
    const value = v instanceof Date ? v.toISOString() : v === undefined ? "" : String(v).trim();
    if (value) params[name] = value;
  }
  return { params };
}

const eqNames: (keyof TAuditEventParams)[] = ["actor_type", "actor_id", "action", "target_type", "target_id", "result", "app_id"];

function paramName(f: TFilter): keyof TAuditEventParams | undefined {
  if (f.key === "occurred_at") return f.operator === "gte" ? "from" : f.operator === "lt" ? "to" : undefined;
  return f.operator === "eq" ? eqNames.find((n) => n === f.key) : undefined;
}
