import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { TFormAddSite } from "../types/form-types";
import { useLogicAddSite } from "../logics";
import { TRequestAddSite } from "../types/request-types";
import { describeApiError } from "@/features/common/api-error";

export function useHookAddSite() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<TFormAddSite>();
  const { addSite } = useLogicAddSite();

  const submitHander: SubmitHandler<TRequestAddSite> = (data) => {
    addSite(data)
      .then((_res) => {
        alert("連携サイトを追加しました。");
      })
      .catch((err) => {
        setError(describeApiError(err, { withFields: true }).message);
      });
  };

  return {
    register,
    onSubmitAddSite: handleSubmit(submitHander),
    error,
  };
}
