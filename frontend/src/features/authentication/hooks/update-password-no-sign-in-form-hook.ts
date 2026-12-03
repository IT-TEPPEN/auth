import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormPasswordUpdateNoSignIn } from "../types/form-types";
import { reqPostResetPassword } from "../requests";
import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { describeApiError } from "@/features/common/api-error";

export function useHookPasswordUpdateNoSignInForm() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<TFormPasswordUpdateNoSignIn>();
  const pageNavigation = usePageNavigationDomainService();

  const submitHandler: SubmitHandler<TFormPasswordUpdateNoSignIn> = (data) => {
    if (data.password !== data.confirmPassword) {
      setError("パスワードが一致しません。");
      return;
    }

    setError("");

    const d = { password: data.password };

    reqPostResetPassword(d)
      .then((_res) => {
        pageNavigation.move({ id: "NoLogin/CompleteResetPassword" });
      })
      .catch((err) => {
        setError(describeApiError(err, { withFields: true }).message);
      });
  };

  return {
    register,
    onSubmitUpdatePassword: handleSubmit(submitHandler),
    error,
  };
}
