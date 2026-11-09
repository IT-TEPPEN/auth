import F_Users_Table from "@/features/users/f-users-table";
import { S_Users_CreateAnotherUserModal } from "./s-form-create-another-user";
import {
  P_User_Modal,
  P_User_OpenModal_Add,
} from "@/presentation/user/component/user-modal";

export default function UsersSettingPage() {
  return (
    <>
      <P_User_Modal
        contents={{
          add: <S_Users_CreateAnotherUserModal />,
        }}
      />

      <div className="flex justify-end">
        <P_User_OpenModal_Add />
      </div>

      <div className="mt-3 mb-10">
        <F_Users_Table />
      </div>
    </>
  );
}
