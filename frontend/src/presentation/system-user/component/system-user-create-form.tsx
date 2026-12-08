import { useState } from "react";
import { usePageStateUsecase, useSystemUserUsecase } from "@/di/usecase-context";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm, useFieldArray } from "react-hook-form";
import { z } from "zod";

const schema = z.object({
  username: z.string().min(1, "名前を入れてください"),
  applicationUrls: z.array(z.object({ url: z.string().url("URL の形が正しくありません") })),
});

type TSchema = z.infer<typeof schema>;

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

export function P_SystemUser_CreateForm(props: { onCreated: () => void }) {
  const {
    register,
    handleSubmit,
    control,
    formState: { errors },
  } = useForm<TSchema>({
    resolver: zodResolver(schema),
    defaultValues: { username: "", applicationUrls: [] },
  });
  const { fields, append, remove } = useFieldArray({ name: "applicationUrls", control });
  const usecase = useSystemUserUsecase();
  const pageState = usePageStateUsecase();
  const [sending, setSending] = useState(false);

  const handleCreate = (data: TSchema) => {
    setSending(true);
    usecase
      .create({
        username: data.username,
        applicationUrls: data.applicationUrls.map((item) => item.url),
        applications: [],
      })
      .then((created) => {
        if (!created) return;
        props.onCreated();
        // Open the new system user, where the next step (an access key) is.
        pageState.setSystemUserId(created.id);
      })
      .finally(() => setSending(false));
  };

  return (
    <div className="flex flex-col gap-5">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">システムユーザーを作る</h1>
        <p className="mt-1 text-sm text-slate-600">
          作ったあと、アクセスキーを発行するとアプリからトークンを取れます。あなたが管理者になります。
        </p>
      </div>
      <form
        aria-label="システムユーザーの作成"
        className="flex flex-col gap-4 rounded-lg border border-slate-200 bg-white p-5"
        onSubmit={handleSubmit(handleCreate)}
      >
        <label className="text-sm">
          <span className="mb-1 block font-medium">名前</span>
          <input className={input} type="text" {...register("username")} />
          {errors.username && <span className="text-xs text-red-600">{errors.username.message}</span>}
        </label>

        <div className="text-sm">
          <span className="mb-1 block font-medium">利用アプリケーションURL（任意）</span>
          <div className="flex flex-col gap-2">
            {fields.map((field, index) => (
              <div key={field.id}>
                <div className="flex gap-2">
                  <input
                    className={input}
                    aria-label={`URL ${index + 1}`}
                    placeholder="https://example.com"
                    {...register(`applicationUrls.${index}.url`)}
                  />
                  <button type="button" className="shrink-0 text-xs text-red-700 hover:underline" onClick={() => remove(index)}>
                    削除
                  </button>
                </div>
                {errors.applicationUrls?.[index]?.url && (
                  <span className="text-xs text-red-600">{errors.applicationUrls[index]!.url!.message}</span>
                )}
              </div>
            ))}
            <button
              type="button"
              onClick={() => append({ url: "" })}
              className="self-start rounded-md border border-slate-300 bg-white px-3 py-1 text-sm hover:bg-slate-100"
            >
              URL を追加
            </button>
          </div>
        </div>

        <div className="flex justify-end gap-2">
          <button
            type="button"
            onClick={() => pageState.clearAction()}
            className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
          >
            やめる
          </button>
          <button
            type="submit"
            disabled={sending}
            className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700 disabled:opacity-50"
          >
            作成する
          </button>
        </div>
      </form>
    </div>
  );
}
