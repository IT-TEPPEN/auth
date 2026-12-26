import { useState } from "react";
import { Link } from "react-router";
import F_Groups_Error from "@/features/groups/f-groups-error";
import F_Secrets_List from "./f-secrets-list";
import { useGroupNames } from "./group-names";
import { groupToOpenIn } from "./paths";
import { useSWRSecrets } from "./requests";
import { TSecret } from "./types";

// Every item the user may use, across their groups and those shared with them; each opens beside the
// user's group.
export default function F_Secrets_Screen() {
  const { data: secrets, error } = useSWRSecrets();
  const groups = useGroupNames();
  const openIn = (s: TSecret) => groupToOpenIn(s, groups.ids);
  const [query, setQuery] = useState("");
  const q = query.trim().toLowerCase();
  // Those that need a new secret: the server tells which (ADR-016 §9).
  const needing = (secrets ?? []).filter((s) => s.expiry === "expiring" || s.expiry === "expired");
  const shown = (secrets ?? []).filter(
    (s) => q === "" || [s.name, groups.name(openIn(s)), ...s.tags].some((t) => t.toLowerCase().includes(q))
  );

  return (
    <div className="mx-auto max-w-7xl px-5 py-6">
      <h1 className="text-2xl font-bold text-slate-900">秘密</h1>
      <p className="mt-1 text-sm text-slate-600">
        あなたが入っているグループの秘密の項目と、そのグループに共有された項目です。登録や差し替えは、項目を開いてグループの画面で行います。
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
          <div className="flex flex-col gap-5">
            {needing.length > 0 && (
              <section aria-label="期限が近い・切れた項目" className="flex flex-col gap-2 rounded-lg border border-amber-300 bg-amber-50 p-5">
                <h2 className="font-medium text-amber-900">期限が近い・切れた項目が {needing.length} 件あります</h2>
                <p className="text-sm text-amber-900">
                  秘密を作り直して、差し替えてください。ほかのグループから共有された項目は、持ち主のグループに知らせてください。
                </p>
                <div className="rounded-md bg-white">
                  <F_Secrets_List label="期限が近い・切れた項目の一覧" secrets={needing} openIn={openIn} showGroup />
                </div>
              </section>
            )}
            <div className="flex flex-col gap-3 rounded-lg border border-slate-200 bg-white p-5">
              <input
                type="search"
                aria-label="秘密の項目を探す"
                placeholder="名前・グループ・タグで探す"
                className="w-full max-w-md rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
              />
              <F_Secrets_List label="秘密の項目一覧" secrets={shown} openIn={openIn} showGroup />
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
