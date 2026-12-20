import { useState } from "react";
import { useForm } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { useAccountLabel, userLabel } from "@/features/users/account-label";
import { useSWRUsers } from "@/features/users/requests";
import { useSystemUserChange } from "./change";
import { addManager, changeSystemUser, deleteSystemUser, removeManager } from "./requests";
import { TSystemUser } from "./types";

const smallButton = "shrink-0 whitespace-nowrap text-xs hover:underline disabled:opacity-50";
const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

// One system user with its managers. Its managers and administrators change it (ADR-013); the
// screen only hides what the API would refuse.
export default function F_SystemUsers_Item(props: { systemUser: TSystemUser; me: number | null; admin: boolean }) {
  const { systemUser: s } = props;
  const manages = props.admin || (props.me !== null && s.managers.includes(props.me));
  const { run, error, sending } = useSystemUserChange();
  const [renaming, setRenaming] = useState(false);

  const setActive = (active: boolean) =>
    (active || confirm(`システムユーザー「${s.name}」を止めますか。止めている間は、トークンを取れません。`)) &&
    run(() => changeSystemUser(s.id, { version: s.version, is_active: active }));

  return (
    <li aria-label={s.name} className="flex flex-col gap-2 rounded-md border border-slate-200 p-3">
      {renaming ? (
        <RenameForm systemUser={s} onClose={() => setRenaming(false)} />
      ) : (
        <div className="flex flex-wrap items-start justify-between gap-2">
          <div className="min-w-0">
            <div className="flex items-center gap-2">
              <span className="truncate text-sm font-medium">{s.name}</span>
              {!s.is_active && (
                <span className="whitespace-nowrap rounded bg-slate-200 px-2 py-0.5 text-xs font-medium text-slate-700">止めている</span>
              )}
            </div>
            <span className="block font-mono text-xs text-slate-500">{s.id}</span>
          </div>
          {manages && (
            <div className="flex gap-3">
              <button type="button" className={smallButton} disabled={sending} onClick={() => setRenaming(true)}>
                名前を変える
              </button>
              <button type="button" className={smallButton} disabled={sending} onClick={() => setActive(!s.is_active)}>
                {s.is_active ? "止める" : "動かす"}
              </button>
              <button
                type="button"
                className={`${smallButton} text-red-700`}
                disabled={sending}
                onClick={() => confirm(`システムユーザー「${s.name}」を消しますか。元に戻せません。`) && run(() => deleteSystemUser(s.id))}
              >
                消す
              </button>
            </div>
          )}
        </div>
      )}
      <Managers systemUser={s} me={props.me} manages={manages} run={run} sending={sending} />
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
    </li>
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
  const accountLabel = useAccountLabel();
  const users = useSWRUsers();
  const [selected, setSelected] = useState("");
  const candidates = (users.data ?? []).filter((u) => !s.managers.includes(u.id));

  return (
    <div className="flex flex-col gap-1">
      <ul aria-label={`${s.name} の管理者`} className="flex flex-col">
        {s.managers.map((id) => (
          <li key={id} className="flex items-center justify-between gap-2 text-xs text-slate-700">
            <span className="truncate">
              管理者：{accountLabel(id)}
              {id === s.created_by && "・作成者"}
            </span>
            {props.manages && (
              <button
                type="button"
                className={`${smallButton} text-red-700`}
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
            className="w-full rounded-md border border-slate-300 bg-white px-2 py-1 text-xs"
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
            className="shrink-0 rounded-md border border-slate-300 bg-white px-2 py-1 text-xs hover:bg-slate-100 disabled:opacity-50"
            disabled={selected === "" || sending}
            onClick={async () => (await run(() => addManager(s.id, Number(selected)))) && setSelected("")}
          >
            管理者に足す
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
    <form aria-label={`${s.name} の名前を変える`} className="flex flex-col gap-1" onSubmit={onSubmit}>
      <div className="flex gap-2">
        <input aria-label="名前" className={input} type="text" {...register("name")} />
        <button
          type="button"
          onClick={props.onClose}
          className="shrink-0 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
        >
          やめる
        </button>
        <button
          type="submit"
          disabled={sending}
          className="shrink-0 rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          保存する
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
