import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { useLogicAddOrganization } from "../logics";
import { TFormAddOrganization } from "../types/form-types";
import { describeApiError } from "@/features/common/api-error";

export function useHookAddOrganization() {
  const [error, setError] = useState("");
  const { register, handleSubmit } = useForm<TFormAddOrganization>();
  const { addOrganization } = useLogicAddOrganization();

  const submitHander: SubmitHandler<TFormAddOrganization> = (data) => {
    const d = {
      name: data.name,
      parent: data.parent ? parseInt(data.parent) : null,
    };
    addOrganization(d)
      .then((_res) => {
        alert("組織を追加しました。");
      })
      .catch((err) => {
        setError(describeApiError(err, { withFields: true }).message);
      });
  };

  return {
    register,
    onSubmitAddOrganization: handleSubmit(submitHander),
    error,
  };
}
