import { useState } from "react";
import { useFieldArray, useForm } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { UI_Form_Input, UI_Form_Label, UI_Form_Submit } from "@/ui/form";
import { registerApi } from "./requests";
import { TApi, TRegisterApi } from "./types";

// The API checks the values (ADR-025); the form only shows its answer under each input.

const fieldError = (message: string | undefined) => message && <p className="mt-1 text-sm text-red-500">{message}</p>;

export default function F_Apis_RegisterForm(props: { onRegistered: (api: TApi) => void }) {
  const [message, setMessage] = useState("");
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<TRegisterApi>({ defaultValues: { identifier: "", name: "", description: "", scopes: [] } });
  const scopes = useFieldArray({ control, name: "scopes" });

  const onSubmit = handleSubmit(async (data) => {
    setMessage("");
    try {
      props.onRegistered((await registerApi(data)).data);
    } catch (err) {
      const d = describeApiError(err);
      const formFields = [
        "identifier",
        "name",
        "description",
        ...data.scopes.flatMap((_, i) => [`scopes.${i}.name`, `scopes.${i}.description`] as const),
      ] as const;
      if (!setFieldErrors(d.fields, formFields, setError)) setMessage(describeApiError(err, { withFields: true }).message);
    }
  });

  return (
    <form onSubmit={onSubmit} className="space-y-5">
      <UI_Form_Label id="api-identifier" label="識別子（トークンの宛先 aud。あとから変えられません）" error={errors.identifier?.message}>
        <UI_Form_Input id="api-identifier" type="text" placeholder="https://app.example.com/api" register={register("identifier")} />
      </UI_Form_Label>
      <UI_Form_Label id="api-name" label="名前" error={errors.name?.message}>
        <UI_Form_Input id="api-name" type="text" register={register("name")} />
      </UI_Form_Label>
      <UI_Form_Label id="api-description" label="説明（任意）" error={errors.description?.message}>
        <UI_Form_Input id="api-description" type="text" register={register("description")} />
      </UI_Form_Label>

      <fieldset>
        <legend className="text-sm font-medium text-label">スコープ（英小文字で始め、英小文字・数字・_ . - : だけ）</legend>
        <ul className="mt-2 space-y-2">
          {scopes.fields.map((field, i) => (
            <li key={field.id} className="flex items-start gap-2">
              <div className="w-48 shrink-0">
                <UI_Form_Input aria-label={`スコープ ${i + 1} の名前`} type="text" placeholder="pages:read" register={register(`scopes.${i}.name`)} />
                {fieldError(errors.scopes?.[i]?.name?.message)}
              </div>
              <div className="flex-1">
                <UI_Form_Input aria-label={`スコープ ${i + 1} の説明`} type="text" placeholder="説明（任意）" register={register(`scopes.${i}.description`)} />
                {fieldError(errors.scopes?.[i]?.description?.message)}
              </div>
              <button
                type="button"
                aria-label={`スコープ ${i + 1} を外す`}
                className="rounded-md border border-slate-300 px-3 py-2 text-sm text-slate-700 hover:bg-slate-50"
                onClick={() => scopes.remove(i)}
              >
                外す
              </button>
            </li>
          ))}
        </ul>
        <button
          type="button"
          className="mt-2 rounded-md border border-slate-300 px-3 py-2 text-sm text-slate-700 hover:bg-slate-50"
          onClick={() => scopes.append({ name: "", description: "" })}
        >
          スコープを足す
        </button>
      </fieldset>

      {message && (
        <p role="alert" className="whitespace-pre-line text-red-500">
          {message}
        </p>
      )}
      <UI_Form_Submit isSending={isSubmitting}>登録する</UI_Form_Submit>
    </form>
  );
}
