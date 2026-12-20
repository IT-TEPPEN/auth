import { useForm } from "react-hook-form";
import { TAppAbilities } from "@/features/apps/abilities";
import { TApp } from "@/features/apps/types";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { useSystemUserChange } from "./change";
import F_SystemUsers_Item from "./f-system-user-item";
import { createSystemUser, useSWRSystemUsersOfApp } from "./requests";

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

// The app's system users (ADR-026 §8): its owners create them once an administrator approved the app;
// each one's managers change it (ADR-013).
export default function F_SystemUsers_OfApp(props: { app: TApp; abilities: TAppAbilities }) {
  const { app, abilities } = props;
  const { data: systemUsers } = useSWRSystemUsersOfApp(app.id);
  const owner = abilities.me !== null && app.owners.includes(abilities.me);

  return (
    <div className="flex flex-col gap-3">
      {!app.approval && (
        <p className="text-sm text-slate-600">
          承認されていないアプリは、システムユーザーを持てません。先に、管理者にアプリを承認してもらってください。
        </p>
      )}
      {systemUsers &&
        (systemUsers.length === 0 ? (
          app.approval && <p className="text-sm text-slate-500">システムユーザーはありません。</p>
        ) : (
          <ul aria-label="システムユーザー" className="flex flex-col gap-2">
            {systemUsers.map((s) => (
              <F_SystemUsers_Item key={s.id} systemUser={s} me={abilities.me} admin={abilities.admin} />
            ))}
          </ul>
        ))}
      {app.approval && owner && <CreateForm appId={app.id} />}
      {app.approval && !owner && abilities.admin && (
        <p className="text-xs text-slate-500">システムユーザーを作れるのは、アプリの持ち主だけです。</p>
      )}
    </div>
  );
}

function CreateForm(props: { appId: string }) {
  const { run, error, sending } = useSystemUserChange();
  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors },
  } = useForm<{ name: string }>({ defaultValues: { name: "" } });

  const onSubmit = handleSubmit(async ({ name }) => {
    const done = await run(
      () => createSystemUser({ app_id: props.appId, name }),
      (err) => setFieldErrors(describeApiError(err).fields, ["name"] as const, setError),
    );
    if (done) reset();
  });

  return (
    <form aria-label="システムユーザーを作る" className="flex flex-col gap-1" onSubmit={onSubmit}>
      <div className="flex gap-2">
        <input
          aria-label="新しいシステムユーザーの名前"
          placeholder="名前（例：nightly-batch）"
          className={input}
          type="text"
          {...register("name")}
        />
        <button
          type="submit"
          disabled={sending}
          className="shrink-0 rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          作る
        </button>
      </div>
      {errors.name && <span className="text-xs text-red-600">{errors.name.message}</span>}
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
    </form>
  );
}
