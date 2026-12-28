import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router";
import { TAppAbilities } from "@/features/apps/abilities";
import { TApp } from "@/features/apps/types";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { useAccountLabel } from "@/features/users/account-label";
import { UI_Dialog } from "@/ui/dialog";
import { useSystemUserChange } from "./change";
import { F_SystemUsers_StateBadge } from "./f-system-user-detail";
import { createSystemUser, useSWRSystemUsersOfApp } from "./requests";

const displayDate = (at: string) => new Date(at).toLocaleDateString();

// The app's system users (ADR-026 §8): a table to find one; each opens on its own screen.
export default function F_SystemUsers_OfApp(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const { data: systemUsers } = useSWRSystemUsersOfApp(app.id);
  const accountLabel = useAccountLabel((systemUsers ?? []).flatMap((s) => s.managers));
  const [creating, setCreating] = useState(false);
  const owner = abilities.me !== null && app.owners.includes(abilities.me);
  const base = `/apps/${encodeURIComponent(app.id)}/system-users`;
  // Why the button is off, in one line next to it.
  const blocked = !app.approval ? "アプリが承認されると作れます。" : !owner ? "作れるのは、アプリの持ち主だけです。" : null;

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-slate-600">人がいないところで、このアプリとして API を呼ぶ利用者です。</p>
        <div className="flex items-center gap-3">
          {blocked && <span className="text-xs text-slate-500">{blocked}</span>}
          <button
            type="button"
            disabled={blocked !== null}
            className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700 disabled:bg-slate-300"
            onClick={() => setCreating(true)}
          >
            システムユーザーを作る
          </button>
        </div>
      </div>

      {systemUsers &&
        (systemUsers.length === 0 ? (
          <p className="rounded-lg border border-dashed border-slate-300 p-8 text-center text-sm text-slate-500">
            システムユーザーはまだありません。
          </p>
        ) : (
          <div className="overflow-hidden rounded-lg border border-slate-200 bg-white">
            <table aria-label="システムユーザー" className="w-full text-left text-sm">
              <thead className="bg-slate-50 text-xs text-slate-500">
                <tr>
                  <th className="px-4 py-2 font-normal">名前</th>
                  <th className="px-4 py-2 font-normal">状態</th>
                  <th className="px-4 py-2 font-normal">スコープ</th>
                  <th className="px-4 py-2 font-normal">管理者</th>
                  <th className="px-4 py-2 font-normal">作った日</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {systemUsers.map((s) => (
                  <tr key={s.id} className="hover:bg-slate-50">
                    <td className="px-4 py-2.5">
                      <Link to={`${base}/${encodeURIComponent(s.id)}`} className="font-medium text-sky-700 hover:underline">
                        {s.name}
                      </Link>
                    </td>
                    <td className="px-4 py-2.5">
                      <F_SystemUsers_StateBadge active={s.is_active} />
                    </td>
                    <td className="px-4 py-2.5 text-slate-700">
                      {s.scopes.length} 個
                      {s.scopes.some((x) => !x.in_effect) && (
                        <span className="ml-1 text-xs text-amber-700">
                          （{s.scopes.filter((x) => !x.in_effect).length} 個止まっている）
                        </span>
                      )}
                    </td>
                    <td className="px-4 py-2.5 text-slate-700">
                      {accountLabel(s.managers[0])}
                      {s.managers.length > 1 && <span className="text-slate-500"> ほか {s.managers.length - 1} 人</span>}
                    </td>
                    <td className="px-4 py-2.5 text-slate-500">{displayDate(s.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ))}

      <UI_Dialog title="システムユーザーを作る" open={creating} onClose={() => setCreating(false)}>
        <CreateForm appId={app.id} base={base} onCancel={() => setCreating(false)} />
      </UI_Dialog>
    </div>
  );
}

function CreateForm(props: { appId: string; base: string; onCancel: () => void }) {
  const navigate = useNavigate();
  const { run, error, sending } = useSystemUserChange();
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<{ name: string }>({ defaultValues: { name: "" } });

  const onSubmit = handleSubmit(async ({ name }) => {
    let id = "";
    const done = await run(
      async () => (id = (await createSystemUser({ app_id: props.appId, name })).data.id),
      (err) => setFieldErrors(describeApiError(err).fields, ["name"] as const, setError),
    );
    if (done) navigate(`${props.base}/${encodeURIComponent(id)}`);
  });

  return (
    <form aria-label="システムユーザーを作る" className="flex flex-col gap-4" onSubmit={onSubmit}>
      <div className="flex flex-col gap-1 text-sm">
        <label className="flex flex-col gap-1">
          <span className="font-medium text-slate-700">名前</span>
          <input
            placeholder="例：nightly-batch"
            className="rounded-md border border-slate-300 bg-white px-3 py-2"
            type="text"
            autoFocus
            {...register("name")}
          />
        </label>
        <span className="text-xs text-slate-500">アプリの中で重ならない名前。あとから変えられます。</span>
        {errors.name && <span className="text-xs text-red-600">{errors.name.message}</span>}
      </div>
      <p className="text-xs text-slate-500">作ったあなたが、最初の管理者になります。</p>
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button
          type="button"
          onClick={props.onCancel}
          className="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-100"
        >
          やめる
        </button>
        <button
          type="submit"
          disabled={sending}
          className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          作る
        </button>
      </div>
    </form>
  );
}
