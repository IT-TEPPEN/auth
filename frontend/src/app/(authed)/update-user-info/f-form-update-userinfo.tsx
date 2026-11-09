import {
  F_Input_EmployeeNumber,
  F_Input_FirstName,
  F_Input_LastName,
  F_Input_PhsNumber,
} from "@/features/users/f-users-forms";
import { useHookUserUpdateForm } from "@/features/users/hooks/update-user-form-hook";
import { UI_Form_Submit } from "@/ui/form";

export default function F_UpdateUserInfoForm() {
  const { register, onSubmitUserUpdate, error, isRequesting } =
    useHookUserUpdateForm();

  return (
    <div className="mt-8">
      <form onSubmit={onSubmitUserUpdate}>
        <F_Input_EmployeeNumber register={register("employee_num")} />

        <div className="md:flex mt-5 md:justify-between">
          <F_Input_LastName register={register("last_name")} />

          <div className="mt-5 md:mt-0">
            <F_Input_FirstName register={register("first_name")} />
          </div>
        </div>

        <div className="mt-5">
          <F_Input_PhsNumber register={register("phs_number")} />
        </div>

        {error && (
          <div className="mt-5">
            <p className="text-red-500">{error}</p>
          </div>
        )}

        <div className="mt-16">
          <UI_Form_Submit isSending={isRequesting}>更新</UI_Form_Submit>
        </div>
      </form>
    </div>
  );
}
