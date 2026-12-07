import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { AccessKey } from "@/domain/system-user/entity/access-key";
import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

const schema = z.object({
  name: z.string().min(1, "キー名を入れてください"),
  description: z.string(),
  expiresIn: z
    .preprocess((arg) => (typeof arg === "string" ? parseInt(arg) : arg), z.number().optional())
    .optional(),
  expiresUnit: z.enum(["second", "minute", "hour", "day", "month", "year"]).optional(),
});

type TSchema = z.output<typeof schema>;

const input = "w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm";

function copy(text: string) {
  if (navigator.clipboard?.writeText) return navigator.clipboard.writeText(text);
  // Without the clipboard API (http other than localhost), copy through a selected textarea.
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  document.body.appendChild(textarea);
  textarea.select();
  try {
    document.execCommand("copy");
  } finally {
    document.body.removeChild(textarea);
  }
  return Promise.resolve();
}

export function P_SystemUser_GenerateAccessKeyForm(props: { systemUser: SystemUser; onClose: () => void }) {
  const { systemUser } = props;
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<z.input<typeof schema>, unknown, TSchema>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", description: "", expiresIn: 1, expiresUnit: "month" },
  });
  const usecase = useSystemUserUsecase();
  const [accessKey, setAccessKey] = useState<AccessKey | null>(null);
  const [copied, setCopied] = useState(false);

  const handleCreate = (data: TSchema) => {
    usecase
      .generateAccessKey({
        systemUser,
        name: data.name,
        description: data.description,
        expiresIn: data.expiresIn,
        expiresUnit: data.expiresUnit,
      })
      .then((res) => {
        if (res.isError) {
          alert(res.message);
          return;
        }
        setAccessKey(res.data);
      });
  };

  if (accessKey?.key) {
    const key = accessKey.key;
    return (
      <div className="rounded-md border border-emerald-300 bg-emerald-50 p-4">
        <p className="font-bold text-emerald-900">アクセスキーを発行しました</p>
        <p className="mt-1 text-sm text-emerald-900">
          この値は今だけ表示します。閉じる前にコピーして、安全な場所に保存してください。期限は {accessKey.displayExpiredAt} です。
        </p>
        <div className="mt-3 flex gap-2">
          <input aria-label="発行したアクセスキー" readOnly value={key} className={input + " font-mono"} />
          <button
            type="button"
            className="shrink-0 rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700"
            onClick={() => copy(key).then(() => setCopied(true))}
          >
            {copied ? "コピーしました" : "コピー"}
          </button>
        </div>
        <div className="mt-3 flex justify-end">
          <button
            type="button"
            className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
            onClick={props.onClose}
          >
            閉じる
          </button>
        </div>
      </div>
    );
  }

  return (
    <form
      aria-label="アクセスキーの発行"
      className="flex flex-col gap-3 rounded-md border border-slate-200 bg-slate-50 p-4"
      onSubmit={handleSubmit(handleCreate)}
    >
      <div className="grid gap-3 md:grid-cols-2">
        <label className="text-sm">
          <span className="mb-1 block font-medium">キー名</span>
          <input className={input} type="text" {...register("name")} />
          {errors.name && <span className="text-xs text-red-600">{errors.name.message}</span>}
        </label>
        <div className="grid grid-cols-2 gap-2">
          <label className="text-sm">
            <span className="mb-1 block font-medium">期限</span>
            <input className={input} type="number" min={1} {...register("expiresIn")} />
          </label>
          <label className="text-sm">
            <span className="mb-1 block font-medium">単位</span>
            <select className={input} {...register("expiresUnit")}>
              <option value="second">秒</option>
              <option value="minute">分</option>
              <option value="hour">時間</option>
              <option value="day">日</option>
              <option value="month">か月</option>
              <option value="year">年</option>
            </select>
          </label>
        </div>
      </div>
      <label className="text-sm">
        <span className="mb-1 block font-medium">説明（任意）</span>
        <input className={input} type="text" {...register("description")} />
      </label>
      <div className="flex justify-end gap-2">
        <button
          type="button"
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100"
          onClick={props.onClose}
        >
          やめる
        </button>
        <button type="submit" className="rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700">
          発行する
        </button>
      </div>
    </form>
  );
}
