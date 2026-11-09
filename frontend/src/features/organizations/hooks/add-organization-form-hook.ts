import { useState } from "react";
import { SubmitHandler, useForm } from "react-hook-form";
import { useLogicAddOrganization } from "../logics";
import { TFormAddOrganization } from "../types/form-types";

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
      .catch((_err) => {
        setError("組織の追加に失敗しました。");
      });
  };

  return {
    register,
    onSubmitAddOrganization: handleSubmit(submitHander),
    error,
  };
}
