import F_UpdatePasswordForm from "./f-form-update-password";
import { UI_Card_Center } from "@/ui/card";

export default function UpdatePasswordNoLogin() {
  return (
    <UI_Card_Center title="パスワードリセット">
      <F_UpdatePasswordForm />
    </UI_Card_Center>
  );
}
