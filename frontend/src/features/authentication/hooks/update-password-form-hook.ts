import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormPasswordUpdate } from "../types/form-types";
import { reqPatchPassword } from "../requests";
import { describeApiError } from "@/features/common/api-error";

export function useHookPasswordUpdateForm() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<TFormPasswordUpdate>();

  const submitHandler: SubmitHandler<TFormPasswordUpdate> = (data) => {
    if (data.newPassword !== data.newPasswordConfirm) {
      setError("新しいパスワードが一致しません。");
      return;
    }

    setError("");

    const d = {
      password: data.password,
      new_password: data.newPassword,
    };

    reqPatchPassword(d)
      .then((_res) => {
        alert("パスワードを変更しました。");
      })
      .catch((err) => {
        setError(describeApiError(err, { withFields: true }).message);
      });
  };

  return {
    register,
    onSubmitPasswordUpdate: handleSubmit(submitHandler),
    error,
  };
}
