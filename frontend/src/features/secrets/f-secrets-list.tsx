import { Link } from "react-router";
import { F_Secrets_ExpiryBadge, F_Secrets_RotationBadge, F_Secrets_StatusBadge, F_Secrets_Tags, F_Secrets_UsageBadge } from "./badges";
import { useGroupNames } from "./group-names";
import { secretPath } from "./paths";
import { TSecret } from "./types";

const displayDate = (at: string) => new Date(at).toLocaleDateString();
const note = "whitespace-nowrap rounded px-2 py-0.5 text-xs";

// A list of items, each opening beside the group openIn names. An item another group owns says so;
// an item its own group shares says with how many. showGroup adds the group it opens in.
export default function F_Secrets_List(props: {
  label: string;
  secrets: TSecret[];
  openIn: (s: TSecret) => string;
  showGroup?: boolean;
}) {
  const groups = useGroupNames();
  return (
    <ul aria-label={props.label} className="flex flex-col divide-y divide-slate-100">
      {props.secrets.map((s) => {
        const group = props.openIn(s);
        return (
          <li key={s.id}>
            <Link to={secretPath(s, group)} className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-2 py-2 hover:bg-slate-50">
              <span className="flex min-w-0 flex-wrap items-center gap-2">
                <span className="truncate font-medium text-slate-900">{s.name}</span>
                <F_Secrets_UsageBadge usage={s.usage} />
                <F_Secrets_StatusBadge secret={s} />
                <F_Secrets_ExpiryBadge secret={s} />
                <F_Secrets_RotationBadge secret={s} />
                {group !== s.group_id ? (
                  <span className={`${note} bg-violet-100 text-violet-800`}>{groups.name(s.group_id)}から共有</span>
                ) : (
                  s.shares.length > 0 && <span className={`${note} bg-violet-50 text-violet-700`}>{s.shares.length} グループに共有</span>
                )}
                <F_Secrets_Tags tags={s.tags} />
              </span>
              <span className="flex shrink-0 gap-4 text-xs text-slate-500">
                {props.showGroup && <span>{groups.name(group)}</span>}
                <span>版 {s.version}</span>
                {s.expires_at && <span>期限 {displayDate(s.expires_at)}</span>}
              </span>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
