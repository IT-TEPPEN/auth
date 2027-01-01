import { usageLabel } from "./usages";
import { TSecret, TSecretUsage } from "./types";

const badge = "whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium";

export function F_Secrets_UsageBadge(props: { usage: TSecretUsage }) {
  return <span className={`${badge} bg-slate-100 text-slate-700`}>{usageLabel(props.usage)}</span>;
}

export function F_Secrets_StatusBadge(props: { secret: TSecret }) {
  if (props.secret.status === "active") return <></>;
  return <span className={`${badge} bg-amber-100 text-amber-800`}>停止中</span>;
}

// Only an item that needs a new secret soon, or now, is marked.
export function F_Secrets_ExpiryBadge(props: { secret: TSecret }) {
  switch (props.secret.expiry) {
    case "expiring":
      return <span className={`${badge} bg-amber-100 text-amber-800`}>期限が近い</span>;
    case "expired":
      return <span className={`${badge} bg-red-100 text-red-800`}>期限切れ</span>;
    default:
      return <></>;
  }
}

export function F_Secrets_RotationBadge(props: { secret: TSecret }) {
  if (!props.secret.rotation_failed_at) return <></>;
  return <span className={`${badge} bg-red-100 text-red-800`}>入れ替えに失敗</span>;
}

export function F_Secrets_Tags(props: { tags: string[] }) {
  return (
    <>
      {props.tags.map((t) => (
        <span key={t} className="whitespace-nowrap rounded-full border border-slate-200 px-2 py-0.5 text-xs text-slate-600">
          {t}
        </span>
      ))}
    </>
  );
}
