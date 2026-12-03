import {
  F_Input_NewPassword,
  F_Input_NewPasswordConfirm,
  F_Input_OldPassword,
} from "@/features/authentication/f-authentication-forms";
import { useHookPasswordUpdateForm } from "@/features/authentication/hooks/update-password-form-hook";
import { UI_Form_Submit } from "@/ui/form";

export default function F_PasswordUpdateForm() {
  const { register, onSubmitPasswordUpdate, error } =
    useHookPasswordUpdateForm();

  return (
    <>
      <div className="mt-8">
        <form onSubmit={onSubmitPasswordUpdate}>
          <F_Input_OldPassword register={register("password")} />

          <div className="mt-5">
            <F_Input_NewPassword register={register("newPassword")} />
          </div>

          <div className="mt-5">
            <F_Input_NewPasswordConfirm
              register={register("newPasswordConfirm")}
            />
          </div>

          {error && (
            <div className="mt-5">
              <p className="text-red-500 whitespace-pre-line">{error}</p>
            </div>
          )}

          <div className="mt-5">
            <UI_Form_Submit>変更</UI_Form_Submit>
          </div>
        </form>
      </div>
    </>
  );
}
