import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormUserUpdate } from "../types/form-types";
import { useRouter } from "@/infrastructure/share/lib/navigation";
import { reqPatchUser } from "../requests";
import { useCacheSignInUser } from "@/presentation/authentication/cache";
import { reqPostRefreshToken } from "@/features/authentication/requests";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";

const userInfoFields = ["employee_num", "last_name", "first_name", "phs_number"] as const;

export function useHookUserUpdateForm() {
  const [error, setError] = useState("");
  const cache = useCacheSignInUser();
  const {
    register,
    handleSubmit,
    setError: setFieldError,
    formState: { errors },
  } = useForm<TFormUserUpdate>({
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
    setError("");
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
        const d = describeApiError(err);
        setFieldErrors(d.fields, userInfoFields, setFieldError);
        setError(d.message);
      })
      .finally(() => {
        setIsRequesting(false);
      });
  };

  return {
    onSubmitUserUpdate: handleSubmit(submitHandler),
    register,
    error,
    errors,
    isRequesting,
  };
}
