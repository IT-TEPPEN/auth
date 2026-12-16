import { useAccountLabel } from "@/features/users/account-label";
import { UI_Card_Section } from "@/ui/card";
import { F_Groups_ManagerBadge, F_Groups_MyRoleBadge } from "./badges";
import F_Groups_Error from "./f-groups-error";
import { useSWRGroup } from "./requests";

const displayTime = (at: string) => new Date(at).toLocaleString();

export default function F_Groups_Detail(props: { id: string }) {
  const { data: group, error } = useSWRGroup(props.id);
  const accountLabel = useAccountLabel();

  if (error) return <F_Groups_Error error={error} />;
  if (!group) return <></>;

  return (
    <div className="flex flex-col gap-5">
      <div>
        <div className="flex items-center gap-2">
          <h1 className="text-2xl font-bold text-slate-900">{group.name}</h1>
          <F_Groups_MyRoleBadge group={group} />
        </div>
        <dl className="mt-1 flex flex-wrap gap-x-5 gap-y-1 text-xs text-slate-500">
          <div className="flex gap-1">
            <dt>ID</dt>
            <dd className="font-mono">{group.id}</dd>
          </div>
          <div className="flex gap-1">
            <dt>作成</dt>
            <dd>{displayTime(group.created_at)}</dd>
          </div>
          <div className="flex gap-1">
            <dt>更新</dt>
            <dd>{displayTime(group.updated_at)}</dd>
          </div>
        </dl>
        {group.description && <p className="mt-3 text-sm text-slate-700">{group.description}</p>}
      </div>

      <div className="grid gap-5 lg:grid-cols-2">
        <UI_Card_Section title="メンバー" description="グループの秘密情報を使える人です。管理者は、グループを変えられます。">
          <ul aria-label="メンバー" className="flex flex-col divide-y divide-slate-100">
            {group.members.map((id) => (
              <li key={id} className="flex items-center justify-between gap-2 py-1.5">
                <span className="truncate text-sm">{accountLabel(id)}</span>
                {group.managers.includes(id) && <F_Groups_ManagerBadge />}
              </li>
            ))}
          </ul>
        </UI_Card_Section>

        <UI_Card_Section title="システムユーザー" description="グループの秘密情報を使えるプログラムです。1 つのグループにだけ入れます。">
          {group.system_users.length === 0 ? (
            <p className="text-sm text-slate-500">入っているシステムユーザーはありません。</p>
          ) : (
            <ul aria-label="システムユーザー" className="flex flex-col divide-y divide-slate-100">
              {group.system_users.map((id) => (
                <li key={id} className="py-1.5 font-mono text-sm">
                  {id}
                </li>
              ))}
            </ul>
          )}
        </UI_Card_Section>
      </div>
    </div>
  );
}
