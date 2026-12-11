import useSWRInfinite from "swr/infinite";
import { getRequest } from "../common/requests";
import { describeApiError } from "../common/api-error";
import { TAuditEventPage, TAuditEventParams } from "./types";

export function auditEventQuery(params: TAuditEventParams, cursor?: string): string {
  const q = new URLSearchParams(params as Record<string, string>);
  if (cursor) q.set("cursor", cursor);
  return q.toString();
}

// Pages of 100, newest first; each next page is asked for with the previous page's next_cursor.
// null params ask for nothing.
export function useSWRAuditEvents(params: TAuditEventParams | null) {
  return useSWRInfinite<TAuditEventPage>(
    (index: number, previous: TAuditEventPage | null) => {
      if (!params || (index > 0 && !previous?.next_cursor)) return null;
      return `/api/v3/audit-events?${auditEventQuery(params, previous?.next_cursor ?? undefined)}`;
    },
    (url: string) => getRequest<TAuditEventPage>(url).then((res) => res.data),
    { revalidateFirstPage: false }
  );
}

// Downloads the CSV file the API makes. An error comes back as problem details, described like the others.
export async function downloadAuditEventsCsv(params: TAuditEventParams): Promise<void> {
  const res = await fetch(`/api/v3/audit-events/export?${auditEventQuery(params)}`, { credentials: "include" });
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
