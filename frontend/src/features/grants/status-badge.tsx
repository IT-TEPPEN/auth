import { TGrantStatus } from "./types";

const statuses: Record<TGrantStatus, [string, string]> = {
  requested: ["申し込み中", "bg-amber-100 text-amber-800"],
  approved: ["許可", "bg-emerald-100 text-emerald-800"],
  rejected: ["断られた", "bg-slate-200 text-slate-700"],
};

export function F_Grants_StatusBadge(props: { status: TGrantStatus }) {
  const [label, color] = statuses[props.status];
  return <span className={`whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium ${color}`}>{label}</span>;
}
