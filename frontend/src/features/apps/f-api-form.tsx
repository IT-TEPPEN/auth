import { useState } from "react";
import { AxiosResponse } from "axios";
import { useFieldArray, useForm, type Path } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { grantPolicyLabel } from "@/features/apis/labels";
import { TApi, TApiValues, TGrantPolicy } from "@/features/apis/types";

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

// Creates or changes the API of an app. The API checks the values (scope names too) and the form
// shows its answer under each input; the scopes sent replace all the scopes.
export default function F_Apps_ApiForm(props: {
  label: string;
  submitLabel: string;
  initial: TApiValues;
  send: (values: TApiValues) => Promise<AxiosResponse<TApi>>;
  onSaved: (api: TApi) => void;
  onCancel: () => void;
}) {
  const [message, setMessage] = useState("");
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<TApiValues>({ defaultValues: props.initial });
  const scopes = useFieldArray({ control, name: "scopes" });

  const onSubmit = handleSubmit(async (values) => {
    setMessage("");
    try {
      props.onSaved((await props.send(values)).data);
    } catch (err) {
      const formFields: Path<TApiValues>[] = [
        "name",
        "description",
        "scopes",
        ...values.scopes.flatMap((_, i) => [`scopes.${i}.name`, `scopes.${i}.description`, `scopes.${i}.grant_policy`] as const),
      ];
      const shown = setFieldErrors(describeApiError(err).fields, formFields, setError);
      if (!shown) setMessage(describeApiError(err, { withFields: true }).message);
    }
  });

  return (
    <form aria-label={props.label} className="flex flex-col gap-4" onSubmit={onSubmit}>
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

      <fieldset className="flex flex-col gap-2 text-sm">
        <legend className="mb-1 font-medium">スコープ</legend>
        <p className="text-xs text-slate-500">英小文字で始め、英小文字・数字・_ . - : だけ（例：expenses:read）。</p>
        <p className="text-xs text-slate-500">許し方：「許してから使う」は、アプリが申し込んだあと持ち主が許す。「申し込むと許す」は、申し込んだアプリにすぐ許す。「承認したアプリには申し込むと許す」は、管理者が承認したアプリにはすぐ許し、ほかのアプリには持ち主が許す（承認が外れると、それで許した許可は止まる）。変えても、今ある申し込みと許可は変わらない。</p>
        {scopes.fields.map((field, i) => (
          <div key={field.id} className="flex flex-wrap items-start gap-2 border-b border-slate-100 pb-2">
            <div className="w-2/5">
              <input
                aria-label={`スコープ ${i + 1} の名前`}
                className={`${input} font-mono`}
                type="text"
                placeholder="名前"
                {...register(`scopes.${i}.name`)}
              />
              {errors.scopes?.[i]?.name && <span className="text-xs text-red-600">{errors.scopes[i].name.message}</span>}
            </div>
            <div className="flex-1">
              <input
                aria-label={`スコープ ${i + 1} の説明`}
                className={input}
                type="text"
                placeholder="説明（任意）"
                {...register(`scopes.${i}.description`)}
              />
              {errors.scopes?.[i]?.description && <span className="text-xs text-red-600">{errors.scopes[i].description.message}</span>}
            </div>
            <div className="basis-full" />
            <div className="w-72">
              <select aria-label={`スコープ ${i + 1} の許し方`} className={input} {...register(`scopes.${i}.grant_policy`)}>
                {(Object.keys(grantPolicyLabel) as TGrantPolicy[]).map((p) => (
                  <option key={p} value={p}>
                    {grantPolicyLabel[p]}
                  </option>
                ))}
              </select>
              {errors.scopes?.[i]?.grant_policy && <span className="text-xs text-red-600">{errors.scopes[i].grant_policy.message}</span>}
            </div>
            <button type="button" className="shrink-0 py-1.5 text-xs text-red-700 hover:underline" onClick={() => scopes.remove(i)}>
              {`スコープ ${i + 1} を消す`}
            </button>
          </div>
        ))}
        {errors.scopes?.root?.message && <span className="text-xs text-red-600">{errors.scopes.root.message}</span>}
        {errors.scopes?.message && <span className="text-xs text-red-600">{errors.scopes.message}</span>}
        <div>
          <button
            type="button"
            className="rounded-md border border-slate-300 bg-white px-3 py-1 text-xs hover:bg-slate-100"
            onClick={() => scopes.append({ name: "", description: "", grant_policy: "after_approval" })}
          >
            スコープを足す
          </button>
        </div>
      </fieldset>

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
          {props.submitLabel}
        </button>
      </div>
    </form>
  );
}
