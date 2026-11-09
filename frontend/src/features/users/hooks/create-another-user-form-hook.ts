import { SubmitHandler, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  TSchemaCreateAnotherUser,
  createAnotherUserSchema,
} from "../schemas/schema-create-another-user";
import { reqPostAnotherUser, useSWRUsers } from "../requests";
import { useState } from "react";

export function useHookCreateAnotherUserForm() {
  const {
    register,
    handleSubmit,
    formState: { errors },
    reset,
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
        if (err.response.status === 400) {
          alert(`${err.response.data.detail}`);
          return;
        } else if (err.response.status === 401) {
          alert("セッションが切れました。再ログインしてください。");
          return;
        } else if (err.response.status === 403) {
          alert("ユーザを作成する権限がありません。");
          return;
        } else if (err.response.status === 409) {
          alert(err.response.data.detail);
          return;
        } else {
          alert("入力内容が不適切です。");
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
