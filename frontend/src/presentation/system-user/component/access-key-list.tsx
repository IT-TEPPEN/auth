import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { AccessKey } from "@/domain/system-user/entity/access-key";
import { P_AccessKey_DeleteButton } from "./access-key-delete-button";

function KeyStatus({ accessKey }: { accessKey: AccessKey }) {
  if (accessKey.isExpired)
    return <span className="whitespace-nowrap rounded bg-slate-200 px-2 py-0.5 text-xs text-slate-700">期限切れ</span>;
  if (!accessKey.isActive)
    return <span className="whitespace-nowrap rounded bg-amber-100 px-2 py-0.5 text-xs text-amber-800">無効</span>;
  return <span className="whitespace-nowrap rounded bg-emerald-100 px-2 py-0.5 text-xs text-emerald-800">有効</span>;
}

export function P_AccessKey_List(props: { systemUser: SystemUser; mutate: () => void }) {
  const usecase = useSystemUserUsecase();
  const { systemUser } = props;
  const editable = !systemUser.isDeleted;

  if (systemUser.accessKeys.length === 0)
    return <p className="text-sm text-slate-500">アクセスキーはまだありません。</p>;

  const setActive = (accessKey: AccessKey, isActive: boolean) =>
    usecase.updateAccessKeyStatus({ systemUser, accessKey, isActive }).then((res) => {
      if (res.isError) {
        alert(`アクセスキーを変更できませんでした。\n${res.message}`);
        return;
      }
      props.mutate();
    });

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-slate-200 text-left text-xs text-slate-500">
            <th className="whitespace-nowrap py-2 pr-3 font-medium">キー名</th>
            <th className="whitespace-nowrap py-2 pr-3 font-medium">状態</th>
            <th className="whitespace-nowrap py-2 pr-3 font-medium">作成日</th>
            <th className="whitespace-nowrap py-2 pr-3 font-medium">有効期限</th>
            <th className="py-2" />
          </tr>
        </thead>
        <tbody>
          {systemUser.accessKeys.map((accessKey) => (
            <tr key={accessKey.id} className="border-b border-slate-100 last:border-0">
              <td className="py-2 pr-3">
                <div className="font-medium text-slate-900">{accessKey.name}</div>
                {accessKey.description && <div className="text-xs text-slate-500">{accessKey.description}</div>}
              </td>
              <td className="py-2 pr-3">
                <KeyStatus accessKey={accessKey} />
              </td>
              <td className="whitespace-nowrap py-2 pr-3 text-slate-600">{accessKey.displayCratedAt}</td>
              <td className="whitespace-nowrap py-2 pr-3 text-slate-600">{accessKey.displayExpiredAt}</td>
              <td className="py-2 text-right">
                {editable && (
                  <div className="flex justify-end gap-2">
                    <button
                      type="button"
                      className="whitespace-nowrap rounded border border-slate-300 px-2 py-0.5 text-xs hover:bg-slate-100"
                      onClick={() => setActive(accessKey, !accessKey.isActive)}
                    >
                      {accessKey.isActive ? "無効にする" : "有効にする"}
                    </button>
                    <P_AccessKey_DeleteButton systemUser={systemUser} accessKey={accessKey} mutate={props.mutate} />
                  </div>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
