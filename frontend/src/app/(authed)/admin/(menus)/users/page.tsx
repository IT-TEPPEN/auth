import { useState } from "react";
import F_Users_Table from "@/features/users/f-users-table";
import { TUserStatus } from "@/features/users/types/response-types";
import { S_Users_CreateAnotherUserModal } from "./s-form-create-another-user";
import {
  P_User_Modal,
  P_User_OpenModal_Add,
} from "@/presentation/user/component/user-modal";

export default function UsersSettingPage() {
  const [status, setStatus] = useState<TUserStatus>("active");

  return (
    <>
      <P_User_Modal
        contents={{
          add: <S_Users_CreateAnotherUserModal />,
        }}
      />

      <div className="flex items-center justify-between">
        <label className="flex items-center gap-2 text-sm">
          表示
          <select
            className="rounded border px-2 py-1"
            value={status}
            onChange={(e) => setStatus(e.target.value as TUserStatus)}
          >
            <option value="active">有効なユーザー</option>
            <option value="deactivated">無効なユーザー</option>
            <option value="deleted">削除したユーザー</option>
          </select>
        </label>
        <P_User_OpenModal_Add />
      </div>

      <div className="mt-3 mb-10">
        <F_Users_Table status={status} />
      </div>
    </>
  );
}
