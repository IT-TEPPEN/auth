import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormSignUp } from "../types/form-types";
import { reqPostSignUp } from "../requests";
import { usePageNavigationDomainService } from "@/di/domain-service-provider";

export function useHookSignUpForm() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<TFormSignUp>();
  const pageNavigation = usePageNavigationDomainService();

  const submitHandler: SubmitHandler<TFormSignUp> = (data) => {
    if (data.password !== data.confirmPassword) {
      setError("パスワードが一致しません。");
      return;
    }

    setError("");

    const d = { email: data.email, password: data.password };

    reqPostSignUp(d)
      .then((_res) => {
        pageNavigation.move({ id: "NoLogin/ValidateEmail" });
      })
      .catch((err) => {
        if (err.response.status === 409) {
          setError("既に登録されているメールアドレスです。");
        } else {
          setError("メールアドレスまたはパスワードが不適切です。");
        }
      });
  };

  return { onSubmitSignUp: handleSubmit(submitHandler), register, error };
}
