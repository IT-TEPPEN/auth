import { useState } from "react";
import { useForm } from "react-hook-form";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";
import { UI_Form_Input, UI_Form_Label, UI_Form_Submit } from "@/ui/form";
import { createGroup } from "./requests";
import { TGroup, TNewGroup } from "./types";

// The API checks the values; the form only shows its answer under each input.
export default function F_Groups_CreateForm(props: { onCreated: (group: TGroup) => void }) {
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
    <form onSubmit={onSubmit} className="space-y-5">
      <UI_Form_Label id="group-name" label="名前" error={errors.name?.message}>
        <UI_Form_Input id="group-name" type="text" register={register("name")} />
      </UI_Form_Label>
      <UI_Form_Label id="group-description" label="説明（任意）" error={errors.description?.message}>
        <UI_Form_Input id="group-description" type="text" register={register("description")} />
      </UI_Form_Label>
      <p className="text-sm text-slate-600">作ったあなたが、最初の管理者になります。</p>
      {message && (
        <p role="alert" className="whitespace-pre-line text-red-500">
          {message}
        </p>
      )}
      <UI_Form_Submit isSending={isSubmitting}>作る</UI_Form_Submit>
    </form>
  );
}
