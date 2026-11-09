import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormForgotPasssword } from "../types/form-types";
import { reqPostSendMailForResetPassword } from "../requests";

export function useHookForgotPasswordForm() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<TFormForgotPasssword>();

  const submitHandler: SubmitHandler<TFormForgotPasssword> = (data) => {
    reqPostSendMailForResetPassword(data)
      .then((_res) => {
        alert(`${data.email}にパスワードリセット用のURLを送付しました。`);
      })
      .catch((_err) => {
        setError("メールアドレスが登録されていません。");
      });
  };

  return {
    onSubmitForgotPassword: handleSubmit(submitHandler),
    register,
    error,
  };
}
