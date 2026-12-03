import {
  F_Input_Email,
  F_Input_Password,
} from "@/features/authentication/f-authentication-forms";
import { useHookSignInForm } from "@/features/authentication/hooks/sign-in-form-hook";
import { P_Page_Link } from "@/presentation/page/component";
import { UI_Form_Submit } from "@/ui/form";
import { UI_Text_P } from "@/ui/text";

export default function F_SignInForm() {
  const { register, onSubmitSignIn, error, isRequesting } = useHookSignInForm();

  return (
    <form onSubmit={onSubmitSignIn}>
      <div>
        <F_Input_Email register={register("email")} />
      </div>

      <div className="mt-5">
        <F_Input_Password register={register("password")} />
      </div>

      {error && (
        <div className="mt-5">
          <p className="text-red-500 whitespace-pre-line">{error}</p>
        </div>
      )}

      <div className="grid place-items-end gap-y-3 mt-5">
        <P_Page_Link pageId="NoLogin/SignUp">
          <UI_Text_P design={{ color: "link" }}>
            新しくアカウントを作成する場合
          </UI_Text_P>
        </P_Page_Link>
        <P_Page_Link pageId="NoLogin/PasswordReset">
          <UI_Text_P design={{ color: "link" }}>
            パスワードを忘れた場合
          </UI_Text_P>
        </P_Page_Link>
      </div>

      <div className="mt-10">
        <UI_Form_Submit isSending={isRequesting}>Sign in</UI_Form_Submit>
      </div>
    </form>
  );
}
