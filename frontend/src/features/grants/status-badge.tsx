import { TGrant, TGrantStatus } from "./types";

const statuses: Record<TGrantStatus, [string, string]> = {
  requested: ["申し込み中", "bg-amber-100 text-amber-800"],
  approved: ["許可", "bg-emerald-100 text-emerald-800"],
  rejected: ["断られた", "bg-slate-200 text-slate-700"],
};

// A grant approved with nobody deciding was approved on request (ADR-026 §4).
export function F_Grants_StatusBadge(props: { grant: TGrant }) {
  const { status, decided_by } = props.grant;
  const [label, color] = statuses[status];
  const shown = status === "approved" && decided_by === null ? "許可（申し込むと許す）" : label;
  return <span className={`whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium ${color}`}>{shown}</span>;
}
