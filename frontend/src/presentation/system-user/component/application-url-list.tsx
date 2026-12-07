import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { useState } from "react";

export function P_SystemUser_ApplicationUrlList(props: { systemUser: SystemUser; mutate: () => void }) {
  const usecase = useSystemUserUsecase();
  const { systemUser } = props;
  const [url, setUrl] = useState("");
  const editable = !systemUser.isDeleted;

  return (
    <div className="flex flex-col gap-3">
      {systemUser.applicationUrls.length === 0 ? (
        <p className="text-sm text-slate-500">URL はまだありません。</p>
      ) : (
        <ul aria-label="利用アプリケーションURL" className="flex flex-col divide-y divide-slate-100">
          {systemUser.applicationUrls.map((u) => (
            <li key={u} className="flex items-center justify-between gap-2 py-1.5">
              <span className="truncate text-sm">{u}</span>
              {editable && (
                <button
                  type="button"
                  className="shrink-0 text-xs text-red-700 hover:underline"
                  onClick={() =>
                    usecase.deleteApplicationUrls({
                      systemUser,
                      applicationUrls: [u],
                      options: { onSuccess: () => props.mutate() },
                    })
                  }
                >
                  削除
                </button>
              )}
            </li>
          ))}
        </ul>
      )}

      {editable && (
        <form
          className="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            usecase.addApplicationUrls({
              systemUser,
              applicationUrl: url,
              options: { mutate: () => props.mutate(), onSuccess: () => setUrl("") },
            });
          }}
        >
          <input
            type="text"
            aria-label="追加する URL"
            className="w-full rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm"
            value={url}
            placeholder="https://example.com"
            onChange={(e) => setUrl(e.target.value)}
          />
          <button
            type="submit"
            disabled={url.trim() === ""}
            className="shrink-0 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 disabled:opacity-50"
          >
            追加
          </button>
        </form>
      )}
    </div>
  );
}
