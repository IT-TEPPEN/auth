import { useSWRUsers } from "./requests";
import { TUserStatus } from "./types/response-types";

const TABS: { status: TUserStatus; label: string }[] = [
  { status: "active", label: "有効" },
  { status: "deactivated", label: "無効" },
  { status: "deleted", label: "削除済み" },
];

function Count({ status }: { status: TUserStatus }) {
  const { data } = useSWRUsers(status);
  if (!data) return null;
  return <span className="ml-1.5 rounded-full bg-slate-200 px-2 text-xs text-slate-700">{data.length}</span>;
}

// Each tab shows how many users it has, so an admin sees at a glance whether anyone is deactivated.
export default function F_Users_StatusTabs(props: { status: TUserStatus; onChange: (s: TUserStatus) => void }) {
  return (
    <div role="tablist" aria-label="表示" className="inline-flex rounded-lg bg-slate-100 p-1">
      {TABS.map((tab) => {
        const selected = props.status === tab.status;
        return (
          <button
            key={tab.status}
            type="button"
            role="tab"
            aria-selected={selected}
            className={
              "flex items-center rounded-md px-4 py-1.5 text-sm " +
              (selected ? "bg-white font-bold text-slate-900 shadow-sm" : "text-slate-600 hover:text-slate-900")
            }
            onClick={() => props.onChange(tab.status)}
          >
            {tab.label}
            <Count status={tab.status} />
          </button>
        );
      })}
    </div>
  );
}
