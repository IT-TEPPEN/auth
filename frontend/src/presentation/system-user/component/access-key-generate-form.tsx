import {
  usePageStateUsecase,
  useSystemUserUsecase,
} from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { AccessKey } from "@/domain/system-user/entity/access-key";
import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

const schema = z.object({
  name: z.string().min(1, "Name is required"),
  description: z.string(),
  expiresIn: z
    .preprocess((arg) => {
      if (typeof arg === "string") {
        return parseInt(arg);
      }
      return arg;
    }, z.number().optional())
    .optional(),
  expiresUnit: z
    .enum(["second", "minute", "hour", "day", "month", "year"])
    .optional(),
});

type TSchema = z.output<typeof schema>;

export function P_SystemUser_GenerateAccessKeyForm(props: {
  systemUser: SystemUser;
}) {
  const { systemUser } = props;
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<z.input<typeof schema>, unknown, TSchema>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: "",
      description: "",
      expiresIn: 1,
      expiresUnit: "month",
    },
  });
  const usecase = useSystemUserUsecase();
  const [accessKey, setAccessKey] = useState<AccessKey | null>(null);
  const pageStateUsecase = usePageStateUsecase();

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

  return (
    <div className="flex flex-col gap-8 p-8 w-full">
      {accessKey && accessKey.key ? (
        <>
          <div className="relative w-full bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded-sm shadow-lg">
            <p className="font-bold">Access Key Generated</p>
            <p className="text-sm">Access key generated successfully!</p>
            <div className="flex items-center gap-2 mt-2">
              <input
                type="text"
                value={accessKey.key}
                readOnly
                className="border border-gray-300 rounded-sm px-3 py-2 w-full"
              />
              <button
                onClick={() => {
                  if (navigator.clipboard && navigator.clipboard.writeText) {
                    navigator.clipboard.writeText(accessKey.key!);
                  } else {
                    const textarea = document.createElement("textarea");
                    textarea.value = accessKey.key!;
                    textarea.style.position = "fixed"; // Prevent scrolling to bottom of page in some browsers
                    textarea.style.opacity = "0";
                    document.body.appendChild(textarea);
                    textarea.focus();
                    textarea.select();
                    try {
                      document.execCommand("copy");
                    } finally {
                      document.body.removeChild(textarea);
                    }
                  }
                  alert("Access key copied to clipboard!");
                }}
                className="bg-blue-500 text-white px-4 py-2 rounded-sm"
              >
                Copy
              </button>
            </div>
            <p className="text-sm mt-2">
              This access key will expire in {accessKey.displayExpiredAt}
            </p>

            <button
              onClick={(e) => {
                e.preventDefault();
                e.stopPropagation();
                setAccessKey(null);
              }}
              className="absolute top-2 right-2 text-gray-500 hover:text-gray-700"
              aria-label="Close"
            >
              <svg
                className="w-5 h-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                xmlns="http://www.w3.org/2000/svg"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M6 18L18 6M6 6l12 12"
                />
              </svg>
            </button>
          </div>

          <button
            onClick={(e) => {
              e.preventDefault();
              e.stopPropagation();
              pageStateUsecase.setAction("detail");
            }}
            className="bg-gray-300 text-gray-700 px-4 py-2 rounded-sm"
          >
            閉じる
          </button>
        </>
      ) : (
        <>
          <h2 className="text-lg font-bold">アクセスキーの生成</h2>

          <form
            className="flex flex-col gap-4"
            onSubmit={handleSubmit(handleCreate)}
          >
            <div>
              <label className="block text-sm font-medium mb-1" htmlFor="name">
                アクセスキー名
              </label>
              <input
                className="w-full border border-gray-300 rounded-sm px-3 py-2"
                type="text"
                {...register("name")}
              />
              {errors.name && (
                <p className="text-red-500 text-sm">{errors.name.message}</p>
              )}
            </div>

            <div>
              <label
                className="block text-sm font-medium mb-1"
                htmlFor="description"
              >
                説明
              </label>
              <textarea
                className="w-full border border-gray-300 rounded-sm px-3 py-2"
                {...register("description")}
              />
              {errors.description && <span>{errors.description.message}</span>}
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div>
                <label
                  className="block text-sm font-medium mb-1"
                  htmlFor="expiresIn"
                >
                  期限
                </label>
                <input
                  className="w-full border border-gray-300 rounded-sm px-3 py-2"
                  type="number"
                  {...register("expiresIn")}
                />
                {errors.expiresIn && (
                  <p className="text-red-500 text-sm">
                    {errors.expiresIn.message}
                  </p>
                )}
              </div>

              <div>
                <label
                  className="block text-sm font-medium mb-1"
                  htmlFor="expiresUnit"
                >
                  期限単位
                </label>
                <select
                  className="w-full border border-gray-300 rounded-sm px-3 py-2"
                  {...register("expiresUnit")}
                >
                  <option value="second">秒</option>
                  <option value="minute">分</option>
                  <option value="hour">時間</option>
                  <option value="day">日</option>
                  <option value="month">月</option>
                  <option value="year">年</option>
                </select>
                {errors.expiresUnit && (
                  <p className="text-red-500 text-sm">
                    {errors.expiresUnit.message}
                  </p>
                )}
              </div>
            </div>

            <div className="flex justify-end">
              <button
                type="submit"
                className="bg-blue-500 text-white px-4 py-2 rounded-sm"
              >
                アクセスキーを生成
              </button>
            </div>
          </form>
        </>
      )}
    </div>
  );
}
