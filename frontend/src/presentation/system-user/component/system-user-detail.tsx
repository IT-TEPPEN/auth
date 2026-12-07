import { useState } from "react";
import { SystemUser } from "@/domain/system-user/entity";
import { P_SystemUser_Delete } from "./system-user-delete-button";
import { P_AccessKey_List } from "./access-key-list";
import { P_SystemUser_GenerateAccessKeyForm } from "./access-key-generate-form";
import { P_SystemUser_ApplicationUrlList } from "./application-url-list";
import { P_SystemUser_ManagerList } from "./manager-list";
import { P_SystemUser_ActiveButton } from "./system-user-active-button";
import { P_SystemUser_Section, P_SystemUser_StatusBadge } from "./badges";

// Everything about one system user is on one screen; issuing an access key opens in place.
export function P_SystemUser_Detail(props: { systemUser: SystemUser; mutate: () => void }) {
  const { systemUser } = props;
  const [issuing, setIssuing] = useState(false);
  const editable = !systemUser.isDeleted;

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2">
            <h1 className="text-2xl font-bold text-slate-900">{systemUser.username}</h1>
            <P_SystemUser_StatusBadge systemUser={systemUser} />
          </div>
          <dl className="mt-1 flex flex-wrap gap-x-5 gap-y-1 text-xs text-slate-500">
            <div className="flex gap-1">
              <dt>ID</dt>
              <dd className="font-mono">{systemUser.id}</dd>
            </div>
            <div className="flex gap-1">
              <dt>作成</dt>
              <dd>{systemUser.displayCreatedAt}</dd>
            </div>
            <div className="flex gap-1">
              <dt>更新</dt>
              <dd>{systemUser.displayUpdatedAt}</dd>
            </div>
            {systemUser.isDeleted && (
              <div className="flex gap-1">
                <dt>削除</dt>
                <dd>{systemUser.displayDeletedAt}</dd>
              </div>
            )}
          </dl>
        </div>
        {editable && (
          <div className="flex gap-2">
            <P_SystemUser_ActiveButton systemUser={systemUser} mutate={props.mutate} />
            <P_SystemUser_Delete systemUser={systemUser} mutate={props.mutate} />
          </div>
        )}
      </div>

      {!systemUser.isActive && editable && (
        <p className="rounded-md border border-amber-300 bg-amber-50 px-4 py-2 text-sm text-amber-900">
          止めています。アクセスキーでトークンを取れません。
        </p>
      )}

      <P_SystemUser_Section
        title="アクセスキー"
        description="アプリがトークンを取るときに使います。キーの値は発行したときに一度だけ表示します。"
        action={
          editable &&
          !issuing && (
            <button
              type="button"
              className="shrink-0 whitespace-nowrap rounded-md bg-sky-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-sky-700"
              onClick={() => setIssuing(true)}
            >
              アクセスキーを発行
            </button>
          )
        }
      >
        {issuing && (
          <div className="mb-4">
            <P_SystemUser_GenerateAccessKeyForm
              systemUser={systemUser}
              onClose={() => {
                setIssuing(false);
                props.mutate();
              }}
            />
          </div>
        )}
        <P_AccessKey_List systemUser={systemUser} mutate={props.mutate} />
      </P_SystemUser_Section>

      <div className="grid gap-5 lg:grid-cols-2">
        <P_SystemUser_Section
          title="利用アプリケーションURL"
          description="このシステムユーザーがトークンを使うアプリです。"
        >
          <P_SystemUser_ApplicationUrlList systemUser={systemUser} mutate={props.mutate} />
        </P_SystemUser_Section>

        <P_SystemUser_Section
          title="管理者"
          description="このシステムユーザーを変更できる人です。有効な管理者が 1 人もいなくなるようには外せません。"
        >
          <P_SystemUser_ManagerList systemUser={systemUser} mutate={props.mutate} />
        </P_SystemUser_Section>
      </div>
    </div>
  );
}
