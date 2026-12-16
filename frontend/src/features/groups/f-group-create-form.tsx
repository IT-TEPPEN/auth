import { useState } from "react";
import { useForm } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { createGroup } from "./requests";
import { TGroup, TNewGroup } from "./types";

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

// The API checks the values; the form only shows its answer under each input.
export default function F_Groups_CreateForm(props: { onCreated: (group: TGroup) => void; onCancel: () => void }) {
  const [message, setMessage] = useState("");
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<TNewGroup>({ defaultValues: { name: "", description: "" } });

  const onSubmit = handleSubmit(async (data) => {
    setMessage("");
    try {
      props.onCreated((await createGroup(data)).data);
    } catch (err) {
      const d = describeApiError(err);
      if (!setFieldErrors(d.fields, ["name", "description"] as const, setError)) setMessage(describeApiError(err, { withFields: true }).message);
    }
  });

  return (
    <div className="flex flex-col gap-5">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">グループを作る</h1>
        <p className="mt-1 text-sm text-slate-600">あなたが最初の管理者になります。メンバーとシステムユーザーは、作ったあとに入れます。</p>
      </div>
      <form aria-label="グループの作成" className="flex flex-col gap-4 rounded-lg border border-slate-200 bg-white p-5" onSubmit={onSubmit}>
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
        {message && (
          <p role="alert" className="whitespace-pre-line text-sm text-red-600">
            {message}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <button type="button" onClick={props.onCancel} className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100">
            やめる
          </button>
          <button
            type="submit"
            disabled={isSubmitting}
            className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
          >
            作成する
          </button>
        </div>
      </form>
    </div>
  );
}
