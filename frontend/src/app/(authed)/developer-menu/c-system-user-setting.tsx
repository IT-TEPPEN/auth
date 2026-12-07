import { usePageStateUsecase } from "@/di/usecase-context";
import {
  P_SystemUser_List,
  P_SystemUser_Detail,
  P_SystemUser_CreateForm,
} from "@/presentation/system-user/component";
import {
  P_SystemUser_LoadSystemUserFromQueryParameter,
  P_SystemUser_LoadSystemUsers,
} from "@/presentation/system-user/load-data";
import { useRefreshSystemUsers } from "@/presentation/system-user/cache";

// The list and the chosen system user sit side by side; creating one also opens on the right.
export function C_DeveloperMenu_SystemUserSetting() {
  const pageState = usePageStateUsecase();
  const refreshList = useRefreshSystemUsers();
  const creating = pageState.getAction() === "create";
  const selectedId = creating ? null : pageState.getSystemUserId();

  return (
    <div className="mx-auto max-w-7xl px-5 py-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="text-xs font-medium text-slate-500">開発者メニュー</p>
          <h1 className="text-2xl font-bold text-slate-900">システムユーザー</h1>
          <p className="mt-1 text-sm text-slate-600">
            人ではなくプログラムが使うアカウントです。アクセスキーでトークンを取ります。
          </p>
        </div>
        <button
          type="button"
          className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700"
          onClick={() => pageState.setAction("create")}
        >
          システムユーザーを作る
        </button>
      </div>

      <div className="mt-6 grid gap-6 lg:grid-cols-[18rem_1fr]">
        <aside>
          <P_SystemUser_LoadSystemUsers
            render={({ systemUsers }) => <P_SystemUser_List systemUsers={systemUsers} selectedId={selectedId} />}
          />
        </aside>
        <main className="min-w-0">
          {creating ? (
            <P_SystemUser_CreateForm onCreated={refreshList} />
          ) : selectedId ? (
            <P_SystemUser_LoadSystemUserFromQueryParameter
              render={({ systemUser, mutate }) => (
                <P_SystemUser_Detail
                  systemUser={systemUser}
                  mutate={() => {
                    mutate();
                    refreshList();
                  }}
                />
              )}
            />
          ) : (
            <p className="rounded-lg border border-dashed border-slate-300 p-10 text-center text-sm text-slate-500">
              左の一覧からシステムユーザーを選ぶと、ここにアクセスキーや管理者が表示されます。
            </p>
          )}
        </main>
      </div>
    </div>
  );
}
