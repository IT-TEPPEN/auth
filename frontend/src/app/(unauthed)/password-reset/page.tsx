import F_PasswordResetForm from "./f-form-password-reset";
import { UI_Card_Center } from "@/ui/card";

export default function PasswordReset() {
  return (
    <UI_Card_Center title="パスワードリセット">
      <F_PasswordResetForm />
    </UI_Card_Center>
  );
}
