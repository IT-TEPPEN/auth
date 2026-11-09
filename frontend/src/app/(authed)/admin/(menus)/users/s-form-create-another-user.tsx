import { F_Users_CreateAnotherUserForm } from "@/features/users/f-users-create-another-user-form";
import { UI_Text_H2, UI_Text_P } from "@/ui/text";

export function S_Users_CreateAnotherUserModal() {
  return (
    <div className="w-[90%] md:w-[640px] p-10">
      <UI_Text_H2>ユーザ追加</UI_Text_H2>
      <div className="mt-6">
        <UI_Text_P design={{ size: "sm" }}>
          追加するユーザの情報を入力ください。
        </UI_Text_P>
      </div>
      <div className="mt-10">
        <F_Users_CreateAnotherUserForm />
      </div>
    </div>
  );
}
