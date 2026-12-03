import { F_Input_Email } from "@/features/authentication/f-authentication-forms";
import { useHookSignUpForm } from "@/features/authentication/hooks/sign-up-form-hook";
import { P_Page_Link } from "@/presentation/page/component";
import { UI_Form_Input, UI_Form_Label, UI_Form_Submit } from "@/ui/form";
import { UI_Text_P } from "@/ui/text";

export default function CC_F_SignUpForm() {
  const { register, onSubmitSignUp, error } = useHookSignUpForm();

  return (
    <form onSubmit={onSubmitSignUp}>
      <div>
        <F_Input_Email register={register("email")} />
      </div>

      <div className="mt-5">
        <UI_Form_Label id="password" label="Password">
          <UI_Form_Input
            id="password"
            type="password"
            register={register("password")}
          />
        </UI_Form_Label>
      </div>

      <div className="mt-5">
        <UI_Form_Label id="confirm-password" label="Password (Confirm)">
          <UI_Form_Input
            id="confirm-password"
            type="password"
            register={register("confirmPassword")}
          />
        </UI_Form_Label>
      </div>

      <div className="grid place-items-end gap-y-3 mt-5">
        <P_Page_Link pageId="NoLogin/SignIn">
          <UI_Text_P design={{ color: "link" }}>
            既にアカウントがある方
          </UI_Text_P>
        </P_Page_Link>
      </div>

      {error && (
        <div className="mt-5">
          <p className="text-red-500 whitespace-pre-line">{error}</p>
        </div>
      )}

      <div className="mt-10">
        <UI_Form_Submit>Sign up</UI_Form_Submit>
      </div>
    </form>
  );
}
