import { useState } from "react";
import { Link } from "react-router";
import { F_Groups_MyRoleBadge } from "./badges";
import { TGroup } from "./types";

// The list stays beside the detail, so switching between groups takes one click.
export default function F_Groups_List(props: { groups: TGroup[]; selectedId: string | null }) {
  const [query, setQuery] = useState("");
  const q = query.trim().toLowerCase();
  const shown = props.groups.filter((g) => q === "" || g.name.toLowerCase().includes(q));

  return (
    <div className="flex flex-col gap-3">
      <input
        type="search"
        aria-label="グループを探す"
        placeholder="名前で探す"
        className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      {props.groups.length === 0 ? (
        <p className="rounded-lg border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500">
          入っているグループはまだありません。
        </p>
      ) : (
        <ul aria-label="グループ一覧" className="flex flex-col gap-1">
          {shown.map((g) => {
            const selected = g.id === props.selectedId;
            return (
              <li key={g.id}>
                <Link
                  to={`/groups/${g.id}`}
                  aria-current={selected ? "page" : undefined}
                  className={
                    "block w-full rounded-md border px-3 py-2 " +
                    (selected ? "border-sky-400 bg-sky-50" : "border-transparent hover:bg-white hover:border-slate-200")
                  }
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="truncate font-medium text-slate-900">{g.name}</span>
                    <F_Groups_MyRoleBadge group={g} />
                  </div>
                  <div className="mt-0.5 text-xs text-slate-500">メンバー {g.members.length} 人</div>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
