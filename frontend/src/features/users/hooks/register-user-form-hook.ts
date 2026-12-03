import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { reqPostUser } from "../requests";
import { TFormUserRegister } from "../types/form-types";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { reqPostRefreshToken } from "@/features/authentication/requests";
import { usePageNavigationDomainService } from "@/di/domain-service-provider";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";

const userInfoFields = ["employee_num", "last_name", "first_name", "phs_number"] as const;

export function useHookRegisterUserForm() {
  const [error, setError] = useState("");
  const cache = useCacheSignInUser();
  const {
    register,
    handleSubmit,
    setError: setFieldError,
    formState: { errors },
  } = useForm<TFormUserRegister>();
  const pageNavigation = usePageNavigationDomainService();

  const submitHandler: SubmitHandler<TFormUserRegister> = (data) => {
    setError("");
    reqPostUser(data)
      .then((_res) => {
        reqPostRefreshToken()
          .then((_res) => {
            cache.mutate().then(() => {
              pageNavigation.move({ id: "User/Home" });
            });
          })
          .catch((_err) => {
            pageNavigation.move({ id: "NoLogin/SignIn" });
          });
      })
      .catch((err) => {
        const d = describeApiError(err);
        if (err.response?.status === 401) {
          setError(d.message + "3秒後に自動的にログインページに移動します。");
          setTimeout(() => {
            pageNavigation.move({ id: "NoLogin/SignIn" });
          }, 3000);
          return;
        }
        setFieldErrors(d.fields, userInfoFields, setFieldError);
        setError(d.message);
      });
  };

  return { onSubmitRegisterUser: handleSubmit(submitHandler), register, error, errors };
}
