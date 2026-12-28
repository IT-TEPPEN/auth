import { useState } from "react";
import { useNavigate } from "react-router";
import { useAccountLabel, userLabel } from "@/features/users/account-label";
import { useSWRUsers } from "@/features/users/requests";
import { TGroupAbilities } from "./abilities";
import { F_Groups_ManagerBadge } from "./badges";
import { useGroupChange } from "./change";
import { addManager, addMember, removeManager, removeMember } from "./requests";
import { TGroup } from "./types";

const smallButton = "shrink-0 whitespace-nowrap text-xs hover:underline disabled:opacity-50";

export default function F_Groups_Members(props: { group: TGroup; abilities: TGroupAbilities }) {
  const { group, abilities } = props;
  const accountLabel = useAccountLabel(group.members);
  const users = useSWRUsers();
  const navigate = useNavigate();
  const { run, error, sending } = useGroupChange(group.id);
  const [selected, setSelected] = useState("");

  const candidates = (users.data ?? []).filter((u) => !group.members.includes(u.id));

  const takeOut = async (id: number) => {
    const self = id === abilities.me;
    const question = self
      ? `グループ「${group.name}」から抜けますか。グループの秘密情報を使えなくなります。`
      : `${accountLabel(id)} をグループ「${group.name}」から外しますか。`;
    if (!confirm(question)) return;
    // Leaving a group takes away the right to see it, unless the user manages every group.
    if ((await run(() => removeMember(group.id, id))) && self && !abilities.manages) navigate("/groups");
  };

  return (
    <div className="flex flex-col gap-3">
      <ul aria-label="メンバー" className="flex flex-col divide-y divide-slate-100">
        {group.members.map((id) => {
          const manager = group.managers.includes(id);
          return (
            <li key={id} className="flex items-center justify-between gap-2 py-1.5">
              <span className="truncate text-sm">{accountLabel(id)}</span>
              <span className="flex items-center gap-3">
                {manager && <F_Groups_ManagerBadge />}
                {abilities.manages &&
                  (manager ? (
                    <button type="button" className={`${smallButton} text-slate-700`} disabled={sending}
                      onClick={() => confirm(`${accountLabel(id)} を管理者から外しますか。メンバーには残ります。`) && run(() => removeManager(group.id, id))}>
                      管理者から外す
                    </button>
                  ) : (
                    <button type="button" className={`${smallButton} text-sky-700`} disabled={sending}
                      onClick={() => run(() => addManager(group.id, id))}>
                      管理者にする
                    </button>
                  ))}
                {(abilities.manages || id === abilities.me) && (
                  <button type="button" className={`${smallButton} text-red-700`} disabled={sending} onClick={() => takeOut(id)}>
                    {id === abilities.me ? "抜ける" : "外す"}
                  </button>
                )}
              </span>
            </li>
          );
        })}
      </ul>

      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}

      {abilities.manages && (
        <div className="flex gap-2">
          <select
            aria-label="メンバーに足すユーザー"
            className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
            value={selected}
            onChange={(e) => setSelected(e.target.value)}
          >
            <option value="">ユーザーを選ぶ</option>
            {candidates.map((u) => (
              <option key={u.id} value={u.id}>
                {userLabel(u)}
              </option>
            ))}
          </select>
          <button
            type="button"
            className="shrink-0 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50"
            disabled={selected === "" || sending}
            onClick={async () => (await run(() => addMember(group.id, Number(selected)))) && setSelected("")}
          >
            メンバーに足す
          </button>
        </div>
      )}
    </div>
  );
}
