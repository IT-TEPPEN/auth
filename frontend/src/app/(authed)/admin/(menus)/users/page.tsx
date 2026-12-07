import { useState } from "react";
import F_Users_Table from "@/features/users/f-users-table";
import F_Users_StatusTabs from "@/features/users/f-users-status-tabs";
import { TUserStatus } from "@/features/users/types/response-types";
import { S_Users_CreateAnotherUserModal } from "./s-form-create-another-user";
import { P_User_Modal, P_User_OpenModal_Add } from "@/presentation/user/component/user-modal";
import { AdminPageHeading } from "../page-heading";

export default function UsersSettingPage() {
  const [status, setStatus] = useState<TUserStatus>("active");

  return (
    <>
      <P_User_Modal contents={{ add: <S_Users_CreateAnotherUserModal /> }} />

      <AdminPageHeading
        title="ユーザー"
        description="所属はセルをダブルクリックして選び、管理者はチェックで変えます。使わなくなった人は無効にし、二度と使わない人は削除します。"
        action={<P_User_OpenModal_Add />}
      />

      <div className="mt-5">
        <F_Users_StatusTabs status={status} onChange={setStatus} />
      </div>
      <div className="mt-4">
        <F_Users_Table status={status} />
      </div>
    </>
  );
}
