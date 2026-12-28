import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { useAccountLabel, userLabel } from "@/features/users/account-label";
import { useSWRUsers } from "@/features/users/requests";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { UI_Card_Section } from "@/ui/card";
import { UI_Dialog } from "@/ui/dialog";
import { useSystemUserChange } from "./change";
import F_SystemUsers_Scopes from "./f-system-user-scopes";
import { addManager, changeSystemUser, deleteSystemUser, removeManager, useSWRSystemUser } from "./requests";
import { TSystemUser } from "./types";

const button = "rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50";

export function F_SystemUsers_StateBadge(props: { active: boolean }) {
  return props.active ? (
    <span className="rounded bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">動いている</span>
  ) : (
    <span className="rounded bg-slate-200 px-2 py-0.5 text-xs font-medium text-slate-700">止めている</span>
  );
}

// One system user. Its managers and administrators change it (ADR-013); the screen only hides what the API would refuse.
export default function F_SystemUsers_Detail(props: { id: string; back: { to: string; label: string } }) {
  const { data: s, error } = useSWRSystemUser(props.id);
  const signedIn = useCacheSignInUser();
  const me = signedIn.isLoading || signedIn.isError ? null : signedIn.data.id;
  const admin = !signedIn.isLoading && !signedIn.isError && signedIn.data.isAdmin;

  return (
    <div className="flex flex-col gap-5">
      <Link to={props.back.to} className="text-sm text-sky-700 hover:underline">
        ← {props.back.label}
      </Link>
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {describeApiError(error).message}
        </p>
      )}
      {s && <Loaded systemUser={s} me={me} manages={admin || (me !== null && s.managers.includes(me))} back={props.back.to} />}
    </div>
  );
}

function Loaded(props: { systemUser: TSystemUser; me: number | null; manages: boolean; back: string }) {
  const { systemUser: s, manages } = props;
  const navigate = useNavigate();
  const { run, error, sending } = useSystemUserChange();
  const [renaming, setRenaming] = useState(false);

  const setActive = (active: boolean) =>
    (active || confirm(`システムユーザー「${s.name}」を止めますか。止めている間は、トークンを取れません。`)) &&
    run(() => changeSystemUser(s.id, { version: s.version, is_active: active }));
  const remove = async () =>
    confirm(`システムユーザー「${s.name}」を消しますか。元に戻せません。`) &&
    (await run(() => deleteSystemUser(s.id))) &&
    navigate(props.back);

  return (
    <>
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <h2 className="text-xl font-bold text-slate-900">{s.name}</h2>
            <F_SystemUsers_StateBadge active={s.is_active} />
          </div>
          <p className="mt-1 font-mono text-xs text-slate-500">{s.id}</p>
        </div>
        {manages && (
          <div className="flex gap-2">
            <button type="button" className={button} disabled={sending} onClick={() => setRenaming(true)}>
              名前を変える
            </button>
            <button type="button" className={button} disabled={sending} onClick={() => setActive(!s.is_active)}>
              {s.is_active ? "止める" : "動かす"}
            </button>
          </div>
        )}
      </div>
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}

      <UI_Card_Section title="使えるスコープ" description="トークンに入るのは、ここで選んだスコープだけです。">
        <F_SystemUsers_Scopes systemUser={s} manages={manages} />
      </UI_Card_Section>
      <div className="grid gap-5 lg:grid-cols-2">
        <UI_Card_Section title="管理者" description="このシステムユーザーを変えられる人です。">
          <Managers systemUser={s} me={props.me} manages={manages} run={run} sending={sending} />
        </UI_Card_Section>
      </div>

      {manages && (
        <section
          aria-label="消す"
          className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-red-200 bg-white p-5"
        >
          <div>
            <h3 className="text-sm font-bold text-slate-900">システムユーザーを消す</h3>
            <p className="mt-1 text-xs text-slate-500">元に戻せません。一時的に使えなくするなら「止める」を使います。</p>
          </div>
          <button
            type="button"
            disabled={sending}
            className="rounded-md border border-red-300 bg-white px-3 py-1.5 text-sm text-red-700 hover:bg-red-50 disabled:opacity-50"
            onClick={remove}
          >
            消す
          </button>
        </section>
      )}

      <UI_Dialog title="名前を変える" open={renaming} onClose={() => setRenaming(false)}>
        <RenameForm systemUser={s} onClose={() => setRenaming(false)} />
      </UI_Dialog>
    </>
  );
}

function Managers(props: {
  systemUser: TSystemUser;
  me: number | null;
  manages: boolean;
  run: (change: () => Promise<unknown>) => Promise<boolean>;
  sending: boolean;
}) {
  const { systemUser: s, run, sending } = props;
  const accountLabel = useAccountLabel(s.managers);
  const users = useSWRUsers();
  const [selected, setSelected] = useState("");
  const candidates = (users.data ?? []).filter((u) => !s.managers.includes(u.id));

  return (
    <div className="flex flex-col gap-3">
      <ul aria-label={`${s.name} の管理者`} className="flex flex-col divide-y divide-slate-100">
        {s.managers.map((id) => (
          <li key={id} className="flex items-center justify-between gap-2 py-2 text-sm">
            <span className="truncate">
              {accountLabel(id)}
              {id === s.created_by && <span className="ml-2 text-xs text-slate-500">作った人</span>}
            </span>
            {props.manages && (
              <button
                type="button"
                className="shrink-0 text-xs text-red-700 hover:underline disabled:opacity-50"
                disabled={sending}
                onClick={() =>
                  confirm(
                    id === props.me
                      ? `システムユーザー「${s.name}」の管理者から抜けますか。変えられなくなります。`
                      : `${accountLabel(id)} をシステムユーザー「${s.name}」の管理者から外しますか。`,
                  ) && run(() => removeManager(s.id, id))
                }
              >
                {id === props.me ? "抜ける" : "外す"}
              </button>
            )}
          </li>
        ))}
      </ul>
      {props.manages && (
        <div className="flex gap-2">
          <select
            aria-label={`${s.name} の管理者に足すユーザー`}
            className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
            value={selected}
            onChange={(e) => setSelected(e.target.value)}
          >
            <option value="">ユーザーを選ぶ</option>
            {candidates.map((u) => (
              <option key={u.id} value={u.id}>
                {userLabel(u)}
              </option>
            ))}
          </select>
          <button
            type="button"
            className={`${button} shrink-0`}
            disabled={selected === "" || sending}
            onClick={async () => (await run(() => addManager(s.id, Number(selected)))) && setSelected("")}
          >
            足す
          </button>
        </div>
      )}
    </div>
  );
}

function RenameForm(props: { systemUser: TSystemUser; onClose: () => void }) {
  const { systemUser: s } = props;
  const { run, error, sending } = useSystemUserChange();
  // The version the user started from, so that a change made meanwhile is not overwritten.
  const [version] = useState(s.version);
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<{ name: string }>({ defaultValues: { name: s.name } });

  const onSubmit = handleSubmit(async ({ name }) => {
    const done = await run(
      () => changeSystemUser(s.id, { version, name }),
      (err) => setFieldErrors(describeApiError(err).fields, ["name"] as const, setError),
    );
    if (done) props.onClose();
  });

  return (
    <form aria-label={`${s.name} の名前を変える`} className="flex flex-col gap-4" onSubmit={onSubmit}>
      <label className="flex flex-col gap-1 text-sm">
        <span className="font-medium text-slate-700">名前</span>
        <input className="rounded-md border border-slate-300 bg-white px-3 py-2" type="text" autoFocus {...register("name")} />
        {errors.name && <span className="text-xs text-red-600">{errors.name.message}</span>}
      </label>
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button
          type="button"
          onClick={props.onClose}
          className="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm hover:bg-slate-100"
        >
          やめる
        </button>
        <button
          type="submit"
          disabled={sending}
          className="rounded-md bg-sky-600 px-4 py-2 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          保存する
        </button>
      </div>
    </form>
  );
}
