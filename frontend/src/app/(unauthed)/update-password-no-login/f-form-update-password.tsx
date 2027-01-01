import {
  F_Input_Password,
  F_Input_PasswordConfirm,
} from "@/features/authentication/f-authentication-forms";
import { useHookPasswordUpdateNoSignInForm } from "@/features/authentication/hooks/update-password-no-sign-in-form-hook";
import { UI_Form_Submit } from "@/ui/form";
import { UI_Text_P } from "@/ui/text";

export default function F_UpdatePasswordForm() {
  const { register, onSubmitUpdatePassword, error } =
    useHookPasswordUpdateNoSignInForm();

  return (
    <>
      <UI_Text_P design={{ lineHeight: "2" }}>
        新しいパスワードを設定してください。
        <br />
        サインイン中の端末があれば、すべてサインアウトされます。
        <br />
        あなたがいないときも動くアプリは、そのまま動きます。サインインしたあと、「セッション管理」で止められます。
      </UI_Text_P>

      <div className="mt-8">
        <form onSubmit={onSubmitUpdatePassword}>
          <F_Input_Password register={register("password")} />

          <div className="mt-5">
            <F_Input_PasswordConfirm register={register("confirmPassword")} />
          </div>

          {error && (
            <div className="mt-5">
              <p className="text-red-500 whitespace-pre-line">{error}</p>
            </div>
          )}

          <div className="mt-10">
            <UI_Form_Submit>パスワードリセット</UI_Form_Submit>
          </div>
        </form>
      </div>
    </>
  );
}
