import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormForgotPasssword } from "../types/form-types";
import { reqPostSendMailForResetPassword } from "../requests";
import { describeApiError } from "@/features/common/api-error";

export function useHookForgotPasswordForm() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<TFormForgotPasssword>();

  const submitHandler: SubmitHandler<TFormForgotPasssword> = (data) => {
    reqPostSendMailForResetPassword(data)
      .then((_res) => {
        alert(`${data.email}にパスワードリセット用のURLを送付しました。`);
      })
      .catch((err) => {
        setError(describeApiError(err, { withFields: true }).message);
      });
  };

  return {
    onSubmitForgotPassword: handleSubmit(submitHandler),
    register,
    error,
  };
}
