import { SystemUser } from "@/domain/system-user/entity";

export function P_SystemUser_StatusBadge(props: { systemUser: SystemUser }) {
  const { systemUser } = props;
  if (systemUser.isDeleted)
    return <span className="whitespace-nowrap rounded bg-red-100 px-2 py-0.5 text-xs font-medium text-red-800">削除済み</span>;
  if (!systemUser.isActive)
    return <span className="whitespace-nowrap rounded bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">停止中</span>;
  return <span className="whitespace-nowrap rounded bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">稼働中</span>;
}
