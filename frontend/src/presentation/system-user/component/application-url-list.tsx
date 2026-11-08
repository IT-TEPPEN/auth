import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { useState } from "react";

export function P_SystemUser_ApplicationUrlList(props: {
  systemUser: SystemUser;
  mutate: () => void;
}) {
  const usecase = useSystemUserUsecase();
  const { systemUser } = props;
  const [url, setUrl] = useState("");

  return (
    <div className="flex flex-col gap-2">
      {systemUser.applicationUrls.map((url, index) => (
        <div
          key={index}
          className="flex justify-between items-center py-1 px-2 max-w-2xl"
        >
          <div className="w-full py-1 px-2 border border-slate-300 bg-slate-200 rounded-lg">
            <p className="text-nowrap text-ellipsis">{url}</p>
          </div>
          <div className="w-fit">
            <button
              className="w-20"
              onClick={(e) => {
                e.preventDefault();
                e.stopPropagation();

                usecase.deleteApplicationUrls({
                  systemUser: systemUser,
                  applicationUrls: [url],
                  options: {
                    onSuccess: (_systemUser) => {
                      props.mutate();
                    },
                  },
                });
              }}
            >
              削除
            </button>
          </div>
        </div>
      ))}

      <div className="flex justify-between items-center py-1 px-2 max-w-2xl">
        <div className="w-full">
          <input
            type="text"
            className="appearance-none w-full py-1 px-2 bg-white border border-slate-300 rounded-lg"
            value={url}
            placeholder="https://example.com"
            onChange={(e) => {
              setUrl(e.target.value);
            }}
          />
        </div>
        <div className="w-fit">
          <button
            className="w-20"
            onClick={(e) => {
              e.preventDefault();
              e.stopPropagation();

              usecase.addApplicationUrls({
                systemUser: systemUser,
                applicationUrl: url,
                options: {
                  mutate: () => {
                    props.mutate();
                  },
                  onSuccess: (_systemUser) => {
                    setUrl("");
                  },
                },
              });
            }}
          >
            追加
          </button>
        </div>
        <div>
          <button
            className="w-20"
            onClick={(e) => {
              e.preventDefault();
              e.stopPropagation();

              setUrl("");
            }}
          >
            キャンセル
          </button>
        </div>
      </div>
    </div>
  );
}
