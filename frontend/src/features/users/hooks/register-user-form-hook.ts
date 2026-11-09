import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { reqPostUser } from "../requests";
import { TFormUserRegister } from "../types/form-types";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { reqPostRefreshToken } from "@/features/authentication/requests";
import { usePageNavigationDomainService } from "@/di/domain-service-provider";

export function useHookRegisterUserForm() {
  const [error, setError] = useState("");
  const cache = useCacheSignInUser();
  const { register, handleSubmit } = useForm<TFormUserRegister>();
  const pageNavigation = usePageNavigationDomainService();

  const submitHandler: SubmitHandler<TFormUserRegister> = (data) => {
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
        if (err.response?.status === 409) {
          setError(err.response.data.detail);
        } else if (err.response?.status === 400) {
          setError("入力内容が不適切です。");
        } else if (err.response?.status === 401) {
          setError(
            err.response.data.detail +
              "3秒後に自動的にログインページに移動します。"
          );
          setTimeout(() => {
            pageNavigation.move({ id: "NoLogin/SignIn" });
          }, 3000);
        } else {
          setError("予期せぬエラーが発生しました。");
        }
      });
  };

  return { onSubmitRegisterUser: handleSubmit(submitHandler), register, error };
}
