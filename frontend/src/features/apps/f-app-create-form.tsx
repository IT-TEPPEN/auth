import { useState } from "react";
import { useForm } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import AppFields from "./app-fields";
import { createApp } from "./requests";
import { TApp, TNewApp } from "./types";

// The API checks the values; the form only shows its answer under each input.
export default function F_Apps_CreateForm(props: { onCreated: (app: TApp) => void; onCancel: () => void }) {
  const [message, setMessage] = useState("");
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<TNewApp>({ defaultValues: { name: "", description: "", url: "" } });

  const onSubmit = handleSubmit(async (data) => {
    setMessage("");
    try {
      props.onCreated((await createApp(data)).data);
    } catch (err) {
      const d = describeApiError(err);
      if (!setFieldErrors(d.fields, ["name", "description", "url"] as const, setError))
        setMessage(describeApiError(err, { withFields: true }).message);
    }
  });

  return (
    <div className="flex flex-col gap-5">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">アプリを作る</h1>
        <p className="mt-1 text-sm text-slate-600">あなたが最初の持ち主になります。API と、ほかの持ち主は、作ったあとに足します。</p>
      </div>
      <form aria-label="アプリの作成" className="flex flex-col gap-4 rounded-lg border border-slate-200 bg-white p-5" onSubmit={onSubmit}>
        <AppFields register={register} errors={errors} />
        {message && (
          <p role="alert" className="whitespace-pre-line text-sm text-red-600">
            {message}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <button
            type="button"
            onClick={props.onCancel}
            className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
          >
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
