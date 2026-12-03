import {
  F_Input_EmployeeNumber,
  F_Input_FirstName,
  F_Input_LastName,
  F_Input_PhsNumber,
} from "@/features/users/f-users-forms";
import { useHookRegisterUserForm } from "@/features/users/hooks/register-user-form-hook";
import { UI_Form_Submit } from "@/ui/form";
import { UI_Text_P } from "@/ui/text";

export default function F_RegisterUserInfoForm() {
  const { register, onSubmitRegisterUser, error, errors } = useHookRegisterUserForm();

  return (
    <>
      <UI_Text_P>あなたの情報を入れてください。</UI_Text_P>

      <div className="mt-8">
        <form onSubmit={onSubmitRegisterUser}>
          <F_Input_EmployeeNumber register={register("employee_num")} error={errors.employee_num?.message} />

          <div className="md:flex mt-5 md:justify-between">
            <F_Input_LastName register={register("last_name")} error={errors.last_name?.message} />

            <div className="mt-5 md:mt-0">
              <F_Input_FirstName register={register("first_name")} error={errors.first_name?.message} />
            </div>
          </div>

          <div className="mt-5">
            <F_Input_PhsNumber register={register("phs_number")} error={errors.phs_number?.message} />
          </div>

          {error && (
            <div className="mt-5">
              <p className="text-red-500 whitespace-pre-line">{error}</p>
            </div>
          )}

          <div className="mt-10">
            <UI_Form_Submit>登録</UI_Form_Submit>
          </div>
        </form>
      </div>
    </>
  );
}
