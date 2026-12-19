import { useNavigate, useParams, useSearchParams } from "react-router";
import F_Groups_CreateForm from "./f-group-create-form";
import F_Groups_Detail from "./f-group-detail";
import F_Groups_Error from "./f-groups-error";
import F_Groups_List from "./f-groups-list";
import F_Secrets_Pane from "@/features/secrets/f-secret-pane";
import { useSWRGroups } from "./requests";

// The list and the chosen group sit side by side; creating one also opens on the right.
export default function F_Groups_Screen() {
  const { id = null, secretId = null } = useParams();
  const [search, setSearch] = useSearchParams();
  const navigate = useNavigate();
  const { data: groups, error, mutate } = useSWRGroups();
  const creating = search.get("action") === "create";

  return (
    <div className="mx-auto max-w-7xl px-5 py-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">グループ</h1>
          <p className="mt-1 text-sm text-slate-600">秘密情報を一緒に使う人とシステムユーザーをまとめます。</p>
        </div>
        {groups && (
          <button
            type="button"
            className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700"
            onClick={() => setSearch({ action: "create" })}
          >
            グループを作る
          </button>
        )}
      </div>

      {error ? (
        <div className="mt-6">
          <F_Groups_Error error={error} />
        </div>
      ) : (
        <div className="mt-6 grid gap-6 lg:grid-cols-[18rem_1fr]">
          <aside>{groups && <F_Groups_List groups={groups} selectedId={creating ? null : id} />}</aside>
          <main className="min-w-0">
            {creating ? (
              <F_Groups_CreateForm
                onCreated={(group) => {
                  mutate();
                  navigate(`/groups/${group.id}`);
                }}
                onCancel={() => setSearch({})}
              />
            ) : id && secretId ? (
              <F_Secrets_Pane groupId={id} secretId={secretId} />
            ) : id ? (
              <F_Groups_Detail id={id} />
            ) : (
              <p className="rounded-lg border border-dashed border-slate-300 p-10 text-center text-sm text-slate-500">
                左の一覧からグループを選ぶと、ここにメンバーやシステムユーザーが表示されます。
              </p>
            )}
          </main>
        </div>
      )}
    </div>
  );
}
