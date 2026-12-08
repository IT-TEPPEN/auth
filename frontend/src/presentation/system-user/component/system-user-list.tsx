import { useState } from "react";
import { usePageStateUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { P_SystemUser_StatusBadge } from "./badges";

// The list stays beside the detail, so switching between system users takes one click.
export function P_SystemUser_List(props: { systemUsers: SystemUser[]; selectedId: string | null }) {
  const pageStateUsecase = usePageStateUsecase();
  const [query, setQuery] = useState("");
  const q = query.trim().toLowerCase();
  const shown = props.systemUsers.filter(
    (s) => q === "" || s.username.toLowerCase().includes(q) || s.id.toLowerCase().includes(q)
  );

  return (
    <div className="flex flex-col gap-3">
      <input
        type="search"
        aria-label="システムユーザーを探す"
        placeholder="名前か ID で探す"
        className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      {props.systemUsers.length === 0 ? (
        <p className="rounded-lg border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          システムユーザーはまだありません。
        </p>
      ) : (
        <ul aria-label="システムユーザー一覧" className="flex flex-col gap-1">
          {shown.map((s) => {
            const selected = s.id === props.selectedId;
            return (
              <li key={s.id}>
                <button
                  type="button"
                  aria-current={selected ? "true" : undefined}
                  className={
                    "w-full rounded-md border px-3 py-2 text-left " +
                    (selected ? "border-sky-400 bg-sky-50" : "border-transparent hover:bg-white hover:border-slate-200")
                  }
                  onClick={() => pageStateUsecase.setSystemUserId(s.id)}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="truncate font-medium text-slate-900">{s.username}</span>
                    <P_SystemUser_StatusBadge systemUser={s} />
                  </div>
                  <div className="mt-0.5 font-mono text-xs text-slate-500">{s.id}</div>
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
