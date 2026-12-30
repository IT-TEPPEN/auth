import { TApi } from "@/features/apis/types";
import { TGrant } from "@/features/grants/types";
import { TApp } from "@/features/apps/types";

export type TWithdrawal = { ends: string[]; goesOn: string[] };

const listed = (names: string[]) => [...new Set(names)].map((n) => `「${n}」`).join("");

// What the app cannot do without its approval, and what does not need it (ADR-010 §2.1, ADR-026 §8). It
// tells what was granted; whether the app really does it, only the audit log tells.
export function withdrawalOf(p: { app: TApp; apis: TApi[]; uses: TGrant[]; usedBy: TGrant[]; signsPeopleIn: boolean }): TWithdrawal {
  const own = p.apis.find((a) => a.app_id === p.app.id);
  const apiName = (g: TGrant) => p.apis.find((a) => a.id === g.api_id)?.name ?? g.api_id;
  const inEffect = p.uses.filter((g) => g.in_effect);
  const delegated = inEffect.filter((g) => g.mode === "delegated");
  const byApproval = delegated.filter((g) => g.approved_by_policy === "on_request_by_approved_app");
  const direct = delegated.filter((g) => !byApproval.includes(g));
  // Not the auth app's own API, which only the app a person signed in to calls.
  const next = delegated.filter((g) => p.apis.find((a) => a.id === g.api_id)?.identifier.includes("/apis/"));
  const asSystemUser = inEffect.filter((g) => g.mode === "system_user");
  const callers = p.usedBy.filter((g) => g.in_effect);

  const ends: string[] = [];
  if (own && next.length > 0) ends.push(`ほかのアプリから呼ばれたときに、続けて${listed(next.map(apiName))}の API を呼ぶこと`);
  if (asSystemUser.length > 0) ends.push(`システムユーザーで、${listed(asSystemUser.map(apiName))}の API を呼ぶこと`);
  if (byApproval.length > 0) {
    ends.push(`サインインした人の代わりに、${listed(byApproval.map(apiName))}の ${byApproval.map((g) => g.scope).join("・")} を使うこと（承認したアプリだけに許されています）`);
  }
  const goesOn: string[] = [];
  if (p.signsPeopleIn) goesOn.push("サインインして使うこと（はじめての人などには、同意画面が出ます）");
  if (callers.length > 0) goesOn.push(`${listed(callers.map((g) => g.app.name))}が、このアプリの API を呼ぶこと`);
  if (direct.length > 0) goesOn.push(`サインインした人の代わりに、${listed(direct.map(apiName))}の API を呼ぶこと`);
  return { ends, goesOn: p.app.stopped ? [] : goesOn };
}
