import {
  F_Input_OrganizationName,
  F_Select_OrganizationParent,
} from "@/features/organizations/f-organizations-forms";
import { useHookAddOrganization } from "@/features/organizations/hooks/add-organization-form-hook";
import { UI_Form_Submit } from "@/ui/form";
import { UI_Text_H2, UI_Text_P } from "@/ui/text";

export default function F_FormAddOrganization() {
  const { register, onSubmitAddOrganization, error } = useHookAddOrganization();

  return (
    <div className="w-[90%] md:w-[640px] p-10">
      <UI_Text_H2>組織追加</UI_Text_H2>
      <div className="mt-6">
        <UI_Text_P design={{ size: "sm" }}>
          追加する組織の情報を入力ください。
        </UI_Text_P>
      </div>
      <div className="mt-10">
        <form onSubmit={onSubmitAddOrganization}>
          <F_Input_OrganizationName register={register("name")} />

          <div className="mt-5">
            <F_Select_OrganizationParent register={register("parent")} />
          </div>

          {error && (
            <div className="mt-5">
              <p className="text-red-500 whitespace-pre-line">{error}</p>
            </div>
          )}

          <div className="mt-10">
            <UI_Form_Submit>追加</UI_Form_Submit>
          </div>
        </form>
      </div>
    </div>
  );
}
