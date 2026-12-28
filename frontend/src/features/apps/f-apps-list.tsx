import { useState } from "react";
import { Link } from "react-router";
import { useSWRApis } from "@/features/apis/requests";
import { F_Apps_ApiBadge, F_Apps_StoppedBadge } from "./badges";
import { TApp } from "./types";

// The list stays beside the detail, so switching between apps takes one click.
export default function F_Apps_List(props: { apps: TApp[]; selectedId: string | null }) {
  const [query, setQuery] = useState("");
  const apis = useSWRApis();
  const withApi = new Set((apis.data ?? []).map((a) => a.app_id));
  const q = query.trim().toLowerCase();
  const shown = props.apps.filter((a) => q === "" || a.name.toLowerCase().includes(q));

  return (
    <div className="flex flex-col gap-3">
      <input
        type="search"
        aria-label="アプリを探す"
        placeholder="名前で探す"
        className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      {props.apps.length === 0 ? (
        <p className="rounded-lg border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          持ち主になっているアプリはまだありません。
        </p>
      ) : (
        <ul aria-label="アプリ一覧" className="flex flex-col gap-1">
          {shown.map((a) => {
            const selected = a.id === props.selectedId;
            return (
              <li key={a.id}>
                <Link
                  to={`/apps/${a.id}`}
                  aria-current={selected ? "page" : undefined}
                  className={
                    "block w-full rounded-md border px-3 py-2 " +
                    (selected ? "border-sky-400 bg-sky-50" : "border-transparent hover:bg-white hover:border-slate-200")
                  }
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="truncate font-medium text-slate-900">{a.name}</span>
                    <span className="flex gap-1">
                      {a.stopped && <F_Apps_StoppedBadge />}
                      {withApi.has(a.id) && <F_Apps_ApiBadge />}
                    </span>
                  </div>
                  <div className="mt-0.5 text-xs text-slate-500">持ち主 {a.owners.length} 人</div>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
