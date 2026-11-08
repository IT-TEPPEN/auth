import F_Organizations_BreadcrumbsListOfParents from "@/features/organizations/f-organizations-parents-breadcrumb-list";
import F_Organizations_MembersTable from "@/features/organizations/f-organizations-members-table";
import { F_Organizations_AddMemberSelectBox } from "@/features/organizations/f-organizations-add-member-selectbox";
import { OrganizationDetail } from "@/domain/organization/entity";
import { UI_Text_H2, UI_Text_H3 } from "@/ui/text";

export default function F_SettingOrganization(props: {
  organization: OrganizationDetail;
}) {
  return (
    <div className="w-[90vw] md:w-[80vw] h-full overflow-auto">
      <div className="p-10">
        <F_Organizations_BreadcrumbsListOfParents
          organizationId={props.organization.id}
        />
        <div className="mt-5">
          <UI_Text_H2>{props.organization.name}</UI_Text_H2>
        </div>

        <div className="mt-10">
          <UI_Text_H3 design={{ size: "lg" }}>メンバー</UI_Text_H3>
        </div>
        <div className="mt-2 overflow-auto">
          <F_Organizations_MembersTable
            organizationId={props.organization.id}
          />
        </div>

        <div className="mt-5 flex justify-center items-center gap-5">
          <div className="max-w-[90%]">
            <F_Organizations_AddMemberSelectBox
              organizationId={props.organization.id}
            />
          </div>
        </div>
      </div>
    </div>
  );
}
