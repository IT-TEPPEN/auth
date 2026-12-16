import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { TGroup } from "./types";

const badge = "whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium";

export function F_Groups_ManagerBadge() {
  return <span className={`${badge} bg-sky-100 text-sky-800`}>管理者</span>;
}

// The signed-in user's place in the group; none for an admin who is not in it.
export function F_Groups_MyRoleBadge(props: { group: TGroup }) {
  const me = useCacheSignInUser();
  if (me.isLoading || me.isError) return <></>;
  if (props.group.managers.includes(me.data.id)) return <F_Groups_ManagerBadge />;
  if (props.group.members.includes(me.data.id)) return <span className={`${badge} bg-slate-100 text-slate-700`}>メンバー</span>;
  return <></>;
}
