import { P_SystemUser_Delete } from "./system-user-delete-button";
import { SystemUser } from "@/domain/system-user/entity";
import { P_SystemUser_MovePageToGenerateAccessKeyForm } from "./move-page-to-generate-access-key-form";
import { P_AccessKey_List } from "./access-key-list";
import { P_SystemUser_ApplicationUrlList } from "./application-url-list";
import { P_SystemUser_ManagerList } from "./manager-list";
import { P_SystemUser_ActiveButton } from "./system-user-active-button";
import { UI_Text_H1, UI_Text_H2 } from "@/ui/text";

export function P_SystemUser_Detail(props: {
  systemUser: SystemUser;
  mutate: () => void;
}) {
  const { systemUser } = props;

  return (
    <div className="flex flex-col gap-8">
      <div className="flex justify-between">
        <div className="flex gap-2">
          {systemUser.isDeleted && (
            <div className="bg-red-100 text-red-800 text-sm font-medium px-2 py-1 rounded-md">
              削除済み
            </div>
          )}
          {!systemUser.isActive && (
            <div className="bg-yellow-100 text-yellow-800 text-sm font-medium px-2 py-1 rounded-md">
              停止中
            </div>
          )}
          <UI_Text_H1>
            システムユーザーの詳細 ({systemUser.username})
          </UI_Text_H1>
        </div>

        <div className="flex gap-2">
          {!systemUser.isDeleted && (
            <>
              <P_SystemUser_MovePageToGenerateAccessKeyForm
                systemUser={systemUser}
              />
              <P_SystemUser_ActiveButton
                systemUser={systemUser}
                mutate={props.mutate}
              />
              <P_SystemUser_Delete
                systemUser={systemUser}
                mutate={props.mutate}
              />
            </>
          )}
        </div>
      </div>

      <div className="flex flex-col gap-4">
        <UI_Text_H2>概要</UI_Text_H2>
        <div className="rounded-lg bg-white border border-slate-300 p-4">
          <div className="flex flex-col gap-4">
            <div className="grid grid-cols-3 gap-4">
              <SystemUserDetailItem title="ID" value={systemUser.id} />
              <SystemUserDetailItem title="名前" value={systemUser.username} />
              <SystemUserDetailItem
                title="状態"
                value={systemUser.displayIsActive}
              />
            </div>

            <div className="grid grid-cols-3 gap-4">
              <SystemUserDetailItem
                title="作成日"
                value={systemUser.displayCreatedAt}
              />
              <SystemUserDetailItem
                title="更新日"
                value={systemUser.displayUpdatedAt}
              />
              <SystemUserDetailItem
                title="削除日"
                value={systemUser.displayDeletedAt}
              />
            </div>
          </div>
        </div>
      </div>

      <div className="flex flex-col gap-4">
        <UI_Text_H2>管理者</UI_Text_H2>
        <p className="text-sm text-slate-600">
          このシステムユーザーを変更できる人です。管理者は、ほかのユーザーを管理者に追加したり、外したりできます。有効な管理者が
          1 人もいなくなるようには外せません。
        </p>

        <P_SystemUser_ManagerList
          systemUser={systemUser}
          mutate={props.mutate}
        />
      </div>

      <div className="flex flex-col gap-4">
        <UI_Text_H2>利用アプリケーションURL</UI_Text_H2>

        <P_SystemUser_ApplicationUrlList
          systemUser={systemUser}
          mutate={props.mutate}
        />
      </div>

      <div className="flex flex-col gap-4">
        <UI_Text_H2>アクセスキー</UI_Text_H2>

        <P_AccessKey_List systemUser={systemUser} mutate={props.mutate} />
      </div>
    </div>
  );
}

function SystemUserDetailItem(props: { title: string; value: string }) {
  return (
    <div className="flex flex-col gap-1">
      <p className="font-bold text-sm">{props.title}</p>
      <p>{props.value}</p>
    </div>
  );
}
