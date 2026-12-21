import { useState } from "react";
import { TGroupAbilities } from "./abilities";
import { useGroupChange } from "./change";
import { useSWRSystemUsers } from "@/features/system-users/requests";
import { addSystemUser, removeSystemUser } from "./requests";
import { TGroup } from "./types";

export default function F_Groups_SystemUsers(props: { group: TGroup; abilities: TGroupAbilities }) {
  const { group, abilities } = props;
  const systemUsers = useSWRSystemUsers();
  const { run, error, sending } = useGroupChange(group.id);
  const [selected, setSelected] = useState("");

  const byId = new Map((systemUsers.data ?? []).map((s) => [s.id, s]));
  // A system user in another group is refused by the API, which alone knows the other groups.
  const candidates = (systemUsers.data ?? []).filter(
    (s) => s.deleted_at === null && !group.system_users.includes(s.id) && abilities.putsIn(s)
  );

  return (
    <div className="flex flex-col gap-3">
      {group.system_users.length === 0 ? (
        <p className="text-sm text-slate-500">入っているシステムユーザーはありません。</p>
      ) : (
        <ul aria-label="システムユーザー" className="flex flex-col divide-y divide-slate-100">
          {group.system_users.map((id) => {
            const s = byId.get(id);
            return (
              <li key={id} className="flex items-center justify-between gap-2 py-1.5">
                <span className="min-w-0">
                  {s && <span className="block truncate text-sm">{s.name}</span>}
                  <span className="block font-mono text-xs text-slate-500">{id}</span>
                </span>
                {abilities.takesOut(s) && (
                  <button
                    type="button"
                    className="shrink-0 whitespace-nowrap text-xs text-red-700 hover:underline disabled:opacity-50"
                    disabled={sending}
                    onClick={() =>
                      confirm(`システムユーザー ${s?.name ?? id} をグループ「${group.name}」から外しますか。グループの秘密情報を使えなくなります。`) &&
                      run(() => removeSystemUser(group.id, id))
                    }
                  >
                    外す
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      )}

      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}

      {abilities.manages && (
        <div className="flex gap-2">
          <select
            aria-label="グループに入れるシステムユーザー"
            className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
            value={selected}
            onChange={(e) => setSelected(e.target.value)}
          >
            <option value="">システムユーザーを選ぶ</option>
            {candidates.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}（{s.id}）
              </option>
            ))}
          </select>
          <button
            type="button"
            className="shrink-0 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50"
            disabled={selected === "" || sending}
            onClick={async () => (await run(() => addSystemUser(group.id, selected))) && setSelected("")}
          >
            グループに入れる
          </button>
        </div>
      )}
    </div>
  );
}
