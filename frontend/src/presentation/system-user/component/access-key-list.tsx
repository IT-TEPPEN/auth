import { useSystemUserUsecase } from "@/di/usecase-context";
import { SystemUser } from "@/domain/system-user/entity";
import { AccessKey } from "@/domain/system-user/entity/access-key";
import { Table } from "@teppen/react-ui";
import { P_AccessKey_DeleteButton } from "./access-key-delete-button";

const short = (d: Date) => d.toLocaleString(undefined, { dateStyle: "short", timeStyle: "short" });

function KeyStatus({ accessKey }: { accessKey: AccessKey }) {
  if (accessKey.isExpired)
    return <span className="whitespace-nowrap rounded bg-slate-200 px-2 py-0.5 text-xs text-slate-700">期限切れ</span>;
  if (!accessKey.isActive)
    return <span className="whitespace-nowrap rounded bg-amber-100 px-2 py-0.5 text-xs text-amber-800">無効</span>;
  return <span className="whitespace-nowrap rounded bg-emerald-100 px-2 py-0.5 text-xs text-emerald-800">有効</span>;
}

// A system user has a few keys at most, so the table has no search bar and no page navigation.
export function P_AccessKey_List(props: { systemUser: SystemUser; mutate: () => void }) {
  const usecase = useSystemUserUsecase();
  const { systemUser } = props;
  const editable = !systemUser.isDeleted;
  const byId = new Map(systemUser.accessKeys.map((k) => [k.id, k]));

  const setActive = (accessKey: AccessKey, isActive: boolean) =>
    usecase.updateAccessKeyStatus({ systemUser, accessKey, isActive }).then((res) => {
      if (res.isError) {
        alert(`アクセスキーを変更できませんでした。\n${res.message}`);
        return;
      }
      props.mutate();
    });

  return (
    <Table
      searchBar={false}
      pagination={false}
      noDataMessage="アクセスキーはまだありません。"
      rows={systemUser.accessKeys.map((k) => ({
        id: k.id,
        name: k.name,
        status: "",
        createdAt: k.createdAt,
        expiredAt: k.expiredAt ? short(k.expiredAt) : "なし",
        actions: "",
      }))}
      cols={[
        {
          key: "name",
          label: "キー名",
          type: "string",
          initialWidth: 200,
          render: (name, row) => (
            <div className="leading-tight">
              <div className="font-medium text-slate-900">{name}</div>
              {byId.get(row.id)?.description && (
                <div className="text-xs text-slate-500">{byId.get(row.id)!.description}</div>
              )}
            </div>
          ),
        },
        {
          key: "status",
          label: "状態",
          type: "string",
          initialWidth: 100,
          render: (_, row) => <KeyStatus accessKey={byId.get(row.id)!} />,
        },
        { key: "createdAt", label: "作成日", type: "date", initialWidth: 160, render: short },
        // A key without an expiry has no date, and row values cannot be null, so this column shows text.
        {
          key: "expiredAt",
          label: "有効期限",
          type: "string",
          initialWidth: 160,
          sortValue: (row) => byId.get(row.id)?.expiredAt ?? null,
        },
        {
          key: "actions",
          label: "操作",
          type: "string",
          initialWidth: 170,
          disableSort: true,
          render: (_, row) => {
            const accessKey = byId.get(row.id)!;
            return (
              editable && (
                <div className="flex gap-2">
                  <button
                    type="button"
                    className="whitespace-nowrap rounded border border-slate-300 px-2 py-0.5 text-xs hover:bg-slate-100"
                    onClick={() => setActive(accessKey, !accessKey.isActive)}
                  >
                    {accessKey.isActive ? "無効にする" : "有効にする"}
                  </button>
                  <P_AccessKey_DeleteButton systemUser={systemUser} accessKey={accessKey} mutate={props.mutate} />
                </div>
              )
            );
          },
        },
      ]}
    />
  );
}
