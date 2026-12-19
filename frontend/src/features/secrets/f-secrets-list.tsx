import { Link } from "react-router";
import { F_Secrets_StatusBadge, F_Secrets_Tags, F_Secrets_UsageBadge } from "./badges";
import { secretPath } from "./paths";
import { TSecret } from "./types";

const displayDate = (at: string) => new Date(at).toLocaleDateString();

// A list of items, each opening in its group. groupName, when given, says which group holds it.
export default function F_Secrets_List(props: { label: string; secrets: TSecret[]; groupName?: (groupId: string) => string }) {
  return (
    <ul aria-label={props.label} className="flex flex-col divide-y divide-slate-100">
      {props.secrets.map((s) => (
        <li key={s.id}>
          <Link to={secretPath(s)} className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-2 py-2 hover:bg-slate-50">
            <span className="flex min-w-0 flex-wrap items-center gap-2">
              <span className="truncate font-medium text-slate-900">{s.name}</span>
              <F_Secrets_UsageBadge usage={s.usage} />
              <F_Secrets_StatusBadge secret={s} />
              <F_Secrets_Tags tags={s.tags} />
            </span>
            <span className="flex shrink-0 gap-4 text-xs text-slate-500">
              {props.groupName && <span>{props.groupName(s.group_id)}</span>}
              <span>版 {s.version}</span>
              {s.expires_at && <span>期限 {displayDate(s.expires_at)}</span>}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
