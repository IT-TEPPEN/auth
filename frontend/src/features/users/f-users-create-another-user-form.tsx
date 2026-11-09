import { UI_Form_Submit } from "@/ui/form";
import { F_Input_Email } from "../authentication/f-authentication-forms";
import {
  F_Input_EmployeeNumber,
  F_Input_FirstName,
  F_Input_LastName,
  F_Input_PhsNumber,
} from "./f-users-forms";
import { useHookCreateAnotherUserForm } from "./hooks/create-another-user-form-hook";

export function F_Users_CreateAnotherUserForm() {
  const { onSubmitCreateAnotherUser, register, errors, isSending } =
    useHookCreateAnotherUserForm();

  return (
    <form className="flex flex-col gap-4" onSubmit={onSubmitCreateAnotherUser}>
      <F_Input_Email
        register={register("email")}
        error={errors.email?.message}
      />

      <F_Input_EmployeeNumber
        register={register("employee_num")}
        error={errors.employee_num?.message}
      />

      <div className="flex gap-2">
        <F_Input_LastName
          register={register("last_name")}
          error={errors.last_name?.message}
        />

        <F_Input_FirstName
          register={register("first_name")}
          error={errors.first_name?.message}
        />
      </div>

      <F_Input_PhsNumber
        register={register("phs_number")}
        error={errors.phs_number?.message}
      />

      <div className="mt-4">
        <UI_Form_Submit isSending={isSending}>ユーザの追加</UI_Form_Submit>
      </div>
    </form>
  );
}
