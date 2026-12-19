import { useState } from "react";
import { useForm } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { useGroupChange } from "./change";
import { changeGroup } from "./requests";
import { TGroup, TNewGroup } from "./types";

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

// Changes the name and the description in place of the heading.
export default function F_Groups_EditForm(props: { group: TGroup; onClose: () => void }) {
  const { group } = props;
  const { run, error, sending } = useGroupChange(group.id);
  // The version the user started from: the shown group is refreshed while they type, and saving on
  // the refreshed version would overwrite a change they have not seen.
  const [version] = useState(group.version);
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<TNewGroup>({ defaultValues: { name: group.name, description: group.description } });

  const onSubmit = handleSubmit(async (data) => {
    const done = await run(
      () => changeGroup(group.id, { ...data, version }),
      (err) => setFieldErrors(describeApiError(err).fields, ["name", "description"] as const, setError)
    );
    if (done) props.onClose();
  });

  return (
    <form aria-label="グループの変更" className="flex flex-col gap-4 rounded-lg border border-slate-200 bg-white p-5" onSubmit={onSubmit}>
      <label className="text-sm">
        <span className="mb-1 block font-medium">名前</span>
        <input className={input} type="text" {...register("name")} />
        {errors.name && <span className="text-xs text-red-600">{errors.name.message}</span>}
      </label>
      <label className="text-sm">
        <span className="mb-1 block font-medium">説明（任意）</span>
        <input className={input} type="text" {...register("description")} />
        {errors.description && <span className="text-xs text-red-600">{errors.description.message}</span>}
      </label>
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button type="button" onClick={props.onClose} className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100">
          やめる
        </button>
        <button
          type="submit"
          disabled={sending}
          className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
        >
          保存する
        </button>
      </div>
    </form>
  );
}
