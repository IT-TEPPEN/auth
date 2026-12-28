import { useState } from "react";
import { useNavigate } from "react-router";
import { useAccountLabel, userLabel } from "@/features/users/account-label";
import { useSWRUsers } from "@/features/users/requests";
import { TAppAbilities } from "./abilities";
import { useAppChange } from "./change";
import { addOwner, removeOwner } from "./requests";
import { TApp } from "./types";

const smallButton = "shrink-0 whitespace-nowrap text-xs hover:underline disabled:opacity-50";

export default function F_Apps_Owners(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const accountLabel = useAccountLabel(app.owners);
  const users = useSWRUsers();
  const navigate = useNavigate();
  const { run, error, sending } = useAppChange(app.id);
  const [selected, setSelected] = useState("");

  const candidates = (users.data ?? []).filter((u) => !app.owners.includes(u.id));

  const takeOut = async (id: number) => {
    const self = id === abilities.me;
    const question = self
      ? `アプリ「${app.name}」の持ち主から抜けますか。アプリと API を変えられなくなります。`
      : `${accountLabel(id)} をアプリ「${app.name}」の持ち主から外しますか。`;
    if (!confirm(question)) return;
    // Leaving takes away the right to see the app, which only owners and admins have.
    if ((await run(() => removeOwner(app.id, id))) && self && !abilities.admin) navigate("/apps");
  };

  return (
    <div className="flex flex-col gap-3">
      <ul aria-label="持ち主" className="flex flex-col divide-y divide-slate-100">
        {app.owners.map((id) => (
          <li key={id} className="flex items-center justify-between gap-2 py-1.5">
            <span className="truncate text-sm">{accountLabel(id)}</span>
            {abilities.owns && (
              <button type="button" className={`${smallButton} text-red-700`} disabled={sending} onClick={() => takeOut(id)}>
                {id === abilities.me ? "抜ける" : "外す"}
              </button>
            )}
          </li>
        ))}
      </ul>

      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}

      {abilities.owns && (
        <div className="flex gap-2">
          <select
            aria-label="持ち主に足すユーザー"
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
            onClick={async () => (await run(() => addOwner(app.id, Number(selected)))) && setSelected("")}
          >
            持ち主に足す
          </button>
        </div>
      )}
    </div>
  );
}
