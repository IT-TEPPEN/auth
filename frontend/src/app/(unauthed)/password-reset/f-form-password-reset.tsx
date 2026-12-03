import { F_Input_Email } from "@/features/authentication/f-authentication-forms";
import { useHookForgotPasswordForm } from "@/features/authentication/hooks/forgot-password-form-hook";
import { P_Page_Link } from "@/presentation/page/component";
import { UI_Form_Submit } from "@/ui/form";
import { UI_Text_P } from "@/ui/text";

export default function F_PasswordResetForm() {
  const { register, onSubmitForgotPassword, error } =
    useHookForgotPasswordForm();

  return (
    <>
      <UI_Text_P design={{ lineHeight: "2" }}>
        メールアドレスを入力してください。
        <br />
        入力いただいたメールアドレス宛てにパスワードリセットのためのURLを送付します。
      </UI_Text_P>

      <div className="mt-8">
        <form onSubmit={onSubmitForgotPassword}>
          <F_Input_Email register={register("email")} />

          <div className="grid place-items-end gap-y-3 mt-5">
            <P_Page_Link pageId="NoLogin/SignIn">
              <UI_Text_P design={{ color: "link" }}>ログインする場合</UI_Text_P>
            </P_Page_Link>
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
