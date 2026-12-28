import { useState } from "react";
import { useForm } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import AppFields from "./app-fields";
import { useAppChange } from "./change";
import { changeApp } from "./requests";
import { TApp, TNewApp } from "./types";

// Changes the name, the description and the URL in place of the heading.
export default function F_Apps_EditForm(props: { app: TApp; onClose: () => void }) {
  const { app } = props;
  const { run, error, sending } = useAppChange(app.id);
  // The version the user started from: the shown app is refreshed while they type, and saving on
  // the refreshed version would overwrite a change they have not seen.
  const [version] = useState(app.version);
  const {
    register,
    handleSubmit,
    setError,
    watch,
    formState: { errors },
  } = useForm<TNewApp>({ defaultValues: { name: app.name, description: app.description, url: app.url } });

  const onSubmit = handleSubmit(async (data) => {
    const done = await run(
      () => changeApp(app.id, { ...data, version }),
      (err) => setFieldErrors(describeApiError(err).fields, ["name", "description", "url"] as const, setError),
    );
    if (done) props.onClose();
  });

  return (
    <form aria-label="アプリの変更" className="flex flex-col gap-4 rounded-lg border border-slate-200 bg-white p-5" onSubmit={onSubmit}>
      <AppFields register={register} errors={errors} />
      {app.approval_request && !app.approval_request.rejected_at && watch("url").trim() !== app.url && (
        <p role="note" className="rounded-md bg-amber-50 p-3 text-sm text-amber-900">
          URL を変えると、待っている承認の申し込みは取り消されます。変えたあとに、申し込み直してください。
        </p>
      )}
      {error && (
        <p role="alert" className="text-sm text-red-600">
          {error}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button
          type="button"
          onClick={props.onClose}
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
        >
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
