import { UI_Text_H1 } from "@/ui/text";
import F_PasswordUpdateForm from "./f-form-password-update";

export default function UpdatePassword() {
  return (
    <>
      <div className="grid place-items-center mt-20">
        <UI_Text_H1 design={{ size: "2xl" }}>パスワード変更</UI_Text_H1>
      </div>

      <div className="w-[90%] md:w-[640px] mx-auto">
        <F_PasswordUpdateForm />
      </div>
    </>
  );
}
