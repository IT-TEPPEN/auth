import { useNavigate, useParams, useSearchParams } from "react-router";
import F_Apps_CreateForm from "./f-app-create-form";
import F_Apps_Detail, { TAppTab } from "./f-app-detail";
import F_Apps_Error from "./f-apps-error";
import F_Apps_List from "./f-apps-list";
import { useSWRApps } from "./requests";

// The list and the chosen app sit side by side; creating one also opens on the right.
export default function F_Apps_Screen() {
  const { id = null, tab, systemUserId = null } = useParams();
  const appTab: TAppTab = systemUserId ? "system-users" : ((tab ?? "overview") as TAppTab);
  const [search, setSearch] = useSearchParams();
  const navigate = useNavigate();
  const { data: apps, error, mutate } = useSWRApps();
  const creating = search.get("action") === "create";

  return (
    <div className="mx-auto max-w-7xl px-5 py-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">アプリ</h1>
          <p className="mt-1 text-sm text-slate-600">
            認証アプリを使うアプリを登録します。持ち主は、アプリと、そのアプリの API（トークンの受け手）を変えられます。
          </p>
        </div>
        {apps && (
          <button
            type="button"
            className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700"
            onClick={() => setSearch({ action: "create" })}
          >
            アプリを作る
          </button>
        )}
      </div>

      {error ? (
        <div className="mt-6">
          <F_Apps_Error error={error} />
        </div>
      ) : (
        <div className="mt-6 grid gap-6 lg:grid-cols-[18rem_1fr]">
          <aside>{apps && <F_Apps_List apps={apps} selectedId={creating ? null : id} />}</aside>
          <main className="min-w-0">
            {creating ? (
              <F_Apps_CreateForm
                onCreated={(app) => {
                  mutate();
                  navigate(`/apps/${app.id}`);
                }}
                onCancel={() => setSearch({})}
              />
            ) : id ? (
              <F_Apps_Detail id={id} tab={appTab} systemUserId={systemUserId} />
            ) : (
              <p className="rounded-lg border border-dashed border-slate-300 p-10 text-center text-sm text-slate-500">
                左の一覧からアプリを選ぶと、ここに持ち主や API が表示されます。
              </p>
            )}
          </main>
        </div>
      )}
    </div>
  );
}
