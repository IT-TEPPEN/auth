import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormUserUpdate } from "../types/form-types";
import { useRouter } from "@/infrastructure/share/lib/navigation";
import { reqPatchUser } from "../requests";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { reqPostRefreshToken } from "@/features/authentication/requests";

export function useHookUserUpdateForm() {
  const [error, setError] = useState("");
  const cache = useCacheSignInUser();
  const { register, handleSubmit } = useForm<TFormUserUpdate>({
    defaultValues: {
      employee_num:
        cache.isLoading || cache.isError ? "" : cache.data.employeeNum,
      first_name: cache.isLoading || cache.isError ? "" : cache.data.firstName,
      last_name: cache.isLoading || cache.isError ? "" : cache.data.lastName,
      phs_number: cache.isLoading || cache.isError ? "" : cache.data.phsNumber,
    },
  });
  const router = useRouter();
  const [isRequesting, setIsRequesting] = useState(false);

  const submitHandler: SubmitHandler<TFormUserUpdate> = (data) => {
    setIsRequesting(true);
    reqPatchUser(data)
      .then((_res) => {
        alert("ユーザ情報を更新しました。");

        reqPostRefreshToken().then(() => {
          cache
            .mutate()
            .then((_res) => {
              router.push("/");
            })
            .catch((_err) => {
              router.push("/");
            });
        });
      })
      .catch((err) => {
        if (err.response?.status === 409) {
          setError(err.response.data.detail);
        } else if (err.response?.status === 400) {
          setError("入力内容が不適切です。");
        } else if (err.response?.status === 401) {
          setError(err.response.data.detail);
        } else {
          setError("予期せぬエラーが発生しました。");
        }
      })
      .finally(() => {
        setIsRequesting(false);
      });
  };

  return {
    onSubmitUserUpdate: handleSubmit(submitHandler),
    register,
    error,
    isRequesting,
  };
}
