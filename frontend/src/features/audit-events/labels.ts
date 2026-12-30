import { TAuditEvent } from "./types";

export const actorTypeLabels: Record<TAuditEvent["actor_type"], string> = {
  user: "ユーザー",
  system_user: "システムユーザー",
  anonymous: "サインインしていない人",
  system: "サーバー",
};

export const resultLabels: Record<TAuditEvent["result"], string> = {
  success: "成功",
  failure: "失敗",
  denied: "権限なし",
};

// Resources of the actions (docs/audit-log.md), offered as "every action of" in the filter.
export const resources: { value: string; label: string }[] = [
  { value: "auth:", label: "サインイン・サインアウト" },
  { value: "users:", label: "ユーザー" },
  { value: "sessions:", label: "セッション" },
  { value: "organizations:", label: "組織" },
  { value: "sites:", label: "サイト" },
  { value: "system_users:", label: "システムユーザー" },
  { value: "access_keys:", label: "アクセスキー" },
  { value: "audit_events:", label: "監査ログ" },
];

export const targetTypes = ["users", "sessions", "organizations", "sites", "system_users", "access_keys"];

export function actorText(e: TAuditEvent): string {
  if (e.actor_email) return e.actor_name ? `${e.actor_name}（${e.actor_email}）` : e.actor_email;
  const label = actorTypeLabels[e.actor_type] ?? e.actor_type;
  return e.actor_id ? `${label} ${e.actor_id}` : label;
}

// The app that did it, or that it was done to; "" for neither. An event may involve other apps too.
export function appIdOf(e: TAuditEvent): string {
  const id = e.details.client_id ?? e.details.app_id ?? (e.target_type === "apps" ? e.target_id : null);
  return typeof id === "string" ? id : "";
}

export function targetText(e: TAuditEvent): string {
  if (e.target_email) return e.target_name ? `${e.target_name}（${e.target_email}）` : e.target_email;
  if (!e.target_type) return "";
  return `${e.target_type}/${e.target_id}`;
}
