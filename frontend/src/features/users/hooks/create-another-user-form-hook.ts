import { SubmitHandler, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  TSchemaCreateAnotherUser,
  createAnotherUserSchema,
} from "../schemas/schema-create-another-user";
import { reqPostAnotherUser, useSWRUsers } from "../requests";
import { useState } from "react";
import { describeApiError, setFieldErrors } from "@/features/common/api-error";

const createUserFields = ["email", "employee_num", "last_name", "first_name", "phs_number"] as const;

export function useHookCreateAnotherUserForm() {
  const {
    register,
    handleSubmit,
    formState: { errors },
    reset,
    setError,
  } = useForm<TSchemaCreateAnotherUser>({
    resolver: zodResolver(createAnotherUserSchema),
  });
  const [isSending, setIsSending] = useState(false);
  const { mutate } = useSWRUsers();

  const submitHandler: SubmitHandler<TSchemaCreateAnotherUser> = (data) => {
    setIsSending(true);
    reqPostAnotherUser(data)
      .then((res) => {
        mutate();
        alert(
          `ユーザー「${data.last_name} ${data.first_name} (${res.data.email})」を作成しました。`
        );
        reset();
      })
      .catch((err) => {
        const d = describeApiError(err);
        // Field errors are shown under the inputs; anything else (a duplicate, no permission, ...) in a dialog.
        if (!setFieldErrors(d.fields, createUserFields, setError)) {
          alert(describeApiError(err, { withFields: true }).message);
        }
      })
      .finally(() => setIsSending(false));
  };

  return {
    onSubmitCreateAnotherUser: handleSubmit(submitHandler),
    register,
    errors,
    isSending,
  };
}
