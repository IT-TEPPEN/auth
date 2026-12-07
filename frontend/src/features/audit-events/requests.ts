import useSWRInfinite from "swr/infinite";
import { getRequest } from "../common/requests";
import { describeApiError } from "../common/api-error";
import { TAuditEventFilter, TAuditEventPage } from "./types";

// The API takes times with an offset: a day is from its start to the start of the next day, in the
// browser's time zone.
function startOfDay(date: string, plusDays = 0): string {
  const d = new Date(`${date}T00:00:00`);
  d.setDate(d.getDate() + plusDays);
  return d.toISOString();
}

export function auditEventQuery(f: TAuditEventFilter, beforeId?: number): string {
  const q = new URLSearchParams();
  if (f.from) q.set("from", startOfDay(f.from));
  if (f.to) q.set("to", startOfDay(f.to, 1));
  for (const key of ["actor_type", "actor_id", "action", "target_type", "target_id", "result"] as const) {
    const v = f[key].trim();
    if (v) q.set(key, v);
  }
  if (beforeId) q.set("before_id", String(beforeId));
  return q.toString();
}

// Pages of 100, newest first; each next page starts below the previous page's last event.
export function useSWRAuditEvents(filter: TAuditEventFilter) {
  return useSWRInfinite<TAuditEventPage>(
    (index: number, previous: TAuditEventPage | null) => {
      if (index > 0 && !previous?.next_before_id) return null;
      return `/api/audit-events?${auditEventQuery(filter, previous?.next_before_id ?? undefined)}`;
    },
    (url: string) => getRequest<TAuditEventPage>(url).then((res) => res.data),
    { revalidateFirstPage: false }
  );
}

// Downloads the CSV file the API makes. An error comes back as JSON, described like the others.
export async function downloadAuditEventsCsv(filter: TAuditEventFilter): Promise<void> {
  const res = await fetch(`/api/audit-events/export?${auditEventQuery(filter)}`, { credentials: "include" });
  if (!res.ok) {
    let data: unknown;
    try {
      data = await res.json();
    } catch {
      data = undefined;
    }
    throw new Error(describeApiError({ response: { status: res.status, data } }).message);
  }
  const name = /filename="([^"]+)"/.exec(res.headers.get("Content-Disposition") ?? "")?.[1] ?? "audit-events.csv";
  const url = URL.createObjectURL(await res.blob());
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  URL.revokeObjectURL(url);
}
