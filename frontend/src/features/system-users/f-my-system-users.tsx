import { Link, useParams } from "react-router";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import F_SystemUsers_Detail, { F_SystemUsers_StateBadge } from "./f-system-user-detail";
import { useSWRSystemUsers } from "./requests";

// The system users the signed-in person manages, of whichever app: the way in for a manager who
// does not own the app and so cannot open the app's screen.
export default function F_SystemUsers_Mine() {
  const { id = null } = useParams();
  return (
    <div className="mx-auto max-w-5xl px-5 py-6">
      {id ? <F_SystemUsers_Detail id={id} back={{ to: "/system-users", label: "自分のシステムユーザー" }} /> : <List />}
    </div>
  );
}

function List() {
  const signedIn = useCacheSignInUser();
  const me = signedIn.isLoading || signedIn.isError ? null : signedIn.data.id;
  const { data: systemUsers } = useSWRSystemUsers();
  const mine = (systemUsers ?? []).filter((s) => me !== null && s.managers.includes(me));

  return (
    <>
      <h1 className="text-2xl font-bold text-slate-900">自分のシステムユーザー</h1>
      <p className="mt-1 text-sm text-slate-600">あなたが管理者になっているシステムユーザーです。作るのは、アプリの画面からです。</p>
      {systemUsers &&
        (mine.length === 0 ? (
          <p className="mt-6 rounded-lg border border-dashed border-slate-300 p-8 text-center text-sm text-slate-500">
            管理しているシステムユーザーはありません。
          </p>
        ) : (
          <div className="mt-6 overflow-hidden rounded-lg border border-slate-200 bg-white">
            <table aria-label="自分のシステムユーザー" className="w-full text-left text-sm">
              <thead className="bg-slate-50 text-xs text-slate-500">
                <tr>
                  <th className="px-4 py-2 font-normal">名前</th>
                  <th className="px-4 py-2 font-normal">アプリ</th>
                  <th className="px-4 py-2 font-normal">状態</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {mine.map((s) => (
                  <tr key={s.id} className="hover:bg-slate-50">
                    <td className="px-4 py-2.5">
                      <Link to={`/system-users/${encodeURIComponent(s.id)}`} className="font-medium text-sky-700 hover:underline">
                        {s.name}
                      </Link>
                    </td>
                    <td className="px-4 py-2.5 text-slate-700">{s.app.name}</td>
                    <td className="px-4 py-2.5">
                      <F_SystemUsers_StateBadge active={s.is_active} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ))}
    </>
  );
}
