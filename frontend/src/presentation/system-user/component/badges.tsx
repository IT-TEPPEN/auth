import { SystemUser } from "@/domain/system-user/entity";

export function P_SystemUser_StatusBadge(props: { systemUser: SystemUser }) {
  const { systemUser } = props;
  if (systemUser.isDeleted)
    return <span className="whitespace-nowrap rounded bg-red-100 px-2 py-0.5 text-xs font-medium text-red-800">削除済み</span>;
  if (!systemUser.isActive)
    return <span className="whitespace-nowrap rounded bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">停止中</span>;
  return <span className="whitespace-nowrap rounded bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">稼働中</span>;
}

export function P_SystemUser_Section(props: {
  title: string;
  description?: string;
  action?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <section aria-label={props.title} className="rounded-lg border border-slate-200 bg-white p-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-base font-bold text-slate-900">{props.title}</h2>
          {props.description && <p className="mt-1 text-xs text-slate-500">{props.description}</p>}
        </div>
        {props.action}
      </div>
      <div className="mt-4">{props.children}</div>
    </section>
  );
}
