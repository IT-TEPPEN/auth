import { useState } from "react";
import { Link } from "react-router";
import F_Groups_Error from "@/features/groups/f-groups-error";
import { useSWRGroups } from "@/features/groups/requests";
import F_Secrets_List from "./f-secrets-list";
import { useSWRSecrets } from "./requests";

// Every item the user may use, across their groups; each opens beside its group.
export default function F_Secrets_Screen() {
  const { data: secrets, error } = useSWRSecrets();
  const groups = useSWRGroups();
  const [query, setQuery] = useState("");
  const q = query.trim().toLowerCase();
  const names = new Map((groups.data ?? []).map((g) => [g.id, g.name]));
  const groupName = (id: string) => names.get(id) ?? id;
  const shown = (secrets ?? []).filter(
    (s) => q === "" || [s.name, groupName(s.group_id), ...s.tags].some((t) => t.toLowerCase().includes(q))
  );

  return (
    <div className="mx-auto max-w-7xl px-5 py-6">
      <h1 className="text-2xl font-bold text-slate-900">秘密</h1>
      <p className="mt-1 text-sm text-slate-600">
        あなたが入っているグループの秘密の項目です。登録や差し替えは、項目を開いてグループの画面で行います。
      </p>

      <div className="mt-6">
        {error ? (
          <F_Groups_Error error={error} />
        ) : !secrets ? (
          <></>
        ) : secrets.length === 0 ? (
          <p className="rounded-lg border border-dashed border-slate-300 p-10 text-center text-sm text-slate-500">
            使える秘密の項目はまだありません。<Link to="/groups" className="text-sky-700 hover:underline">グループ</Link>
            の画面から登録できます。
          </p>
        ) : (
          <div className="flex flex-col gap-3 rounded-lg border border-slate-200 bg-white p-5">
            <input
              type="search"
              aria-label="秘密の項目を探す"
              placeholder="名前・グループ・タグで探す"
              className="w-full max-w-md rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
            <F_Secrets_List label="秘密の項目一覧" secrets={shown} groupName={groupName} />
          </div>
        )}
      </div>
    </div>
  );
}
