import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { useSWRUsers } from "@/features/users/requests";
import { TResponseUserInfo } from "@/features/users/types/response-types";
import { useState } from "react";

const label = (u: TResponseUserInfo) => (u.name ? `${u.name}（${u.email}）` : u.email);

// The users list has active users only, so a manager missing from it is deactivated or deleted
// (ADR-013): such a manager is shown by ID and does not count as an active manager.
export function P_SystemUser_ManagerList(props: {
  systemUser: SystemUser;
  mutate: () => void;
}) {
  const usecase = useSystemUserUsecase();
  const { systemUser } = props;
  const users = useSWRUsers();
  const [selected, setSelected] = useState("");

  const byId = new Map((users.data ?? []).map((u) => [u.id, u]));
  const managerLabel = (id: number) => {
    const u = byId.get(id);
    return u ? label(u) : `ユーザー ID ${id}（無効か削除済み）`;
  };
  const candidates = (users.data ?? []).filter(
    (u) => !systemUser.isManagedBy(u.id)
  );

  return (
    <div className="flex flex-col gap-3">
      <ul aria-label="管理者" className="flex flex-col divide-y divide-slate-100">
        {systemUser.managerIds.map((id) => (
          <li key={id} className="flex items-center justify-between gap-2 py-1.5">
            <span className="truncate text-sm">
              {managerLabel(id)}
              {id === systemUser.ownerId && "・作成者"}
            </span>
            {!systemUser.isDeleted && (
              <button
                type="button"
                className="shrink-0 text-xs text-red-700 hover:underline"
                onClick={(e) => {
                  e.preventDefault();
                  usecase.removeManager({
                    systemUser,
                    userId: id,
                    userLabel: managerLabel(id),
                    onSuccess: () => props.mutate(),
                  });
                }}
              >
                外す
              </button>
            )}
          </li>
        ))}
      </ul>

      {!systemUser.isDeleted && (
        <div className="flex gap-2">
          <select
            aria-label="管理者に追加するユーザー"
            className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
            value={selected}
            onChange={(e) => setSelected(e.target.value)}
          >
            <option value="">ユーザーを選ぶ</option>
            {candidates.map((u) => (
              <option key={u.id} value={u.id}>
                {label(u)}
              </option>
            ))}
          </select>
          <button
            type="button"
            className="shrink-0 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50"
            disabled={selected === ""}
            onClick={(e) => {
              e.preventDefault();
              const u = byId.get(Number(selected));
              if (!u) return;
              usecase.addManager({
                systemUser,
                userId: u.id,
                userLabel: label(u),
                onSuccess: () => {
                  setSelected("");
                  props.mutate();
                },
              });
            }}
          >
            管理者に追加
          </button>
        </div>
      )}
    </div>
  );
}
