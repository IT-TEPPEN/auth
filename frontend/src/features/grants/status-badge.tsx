import { TGrant, TGrantStatus } from "./types";

const statuses: Record<TGrantStatus, [string, string]> = {
  requested: ["申し込み中", "bg-amber-100 text-amber-800"],
  approved: ["許可", "bg-emerald-100 text-emerald-800"],
  rejected: ["断られた", "bg-slate-200 text-slate-700"],
};

// By the policy that approved a grant without anyone (ADR-026 §4).
const byPolicy: Record<NonNullable<TGrant["approved_by_policy"]>, string> = {
  on_request: "許可（申し込むと許す）",
  on_request_by_approved_app: "許可（承認したアプリ）",
};

// A grant approved because the app is approved stops while the app's approval is withdrawn (ADR-026 §8).
export function F_Grants_StatusBadge(props: { grant: TGrant }) {
  const { status, approved_by_policy, in_effect } = props.grant;
  if (status === "approved" && !in_effect) {
    return <span className="whitespace-nowrap rounded bg-slate-200 px-2 py-0.5 text-xs font-medium text-slate-700">止まっている（アプリの承認がない）</span>;
  }
  const [label, color] = statuses[status];
  const shown = status === "approved" && approved_by_policy ? byPolicy[approved_by_policy] : label;
  return <span className={`whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium ${color}`}>{shown}</span>;
}
