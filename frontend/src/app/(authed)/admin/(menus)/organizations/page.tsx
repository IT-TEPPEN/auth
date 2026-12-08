import { AdminPageHeading } from "../page-heading";
import F_FormAddOrganization from "./f-form-add-organization";
import F_SettingOrganization from "./f-setting-organization";
import F_Organizations_Table from "@/features/organizations/f-organizations-table";
import { P_Organization_LoadOrganizationFromQueryParameter } from "@/presentation/organization/load-data";
import { P_Organization_Sidebar } from "@/presentation/organization/component/organization-sidebar";
import {
  P_Organization_Modal,
  P_Organization_OpenModal_AddOrganization,
} from "@/presentation/organization/component/organization-modal";

export default function OrganizationsListPage() {
  return (
    <>
      <P_Organization_Modal
        contents={{
          add: <F_FormAddOrganization />,
        }}
      />
      <P_Organization_Sidebar>
        <P_Organization_LoadOrganizationFromQueryParameter
          render={({ organization }) => (
            <F_SettingOrganization organization={organization} />
          )}
        />
      </P_Organization_Sidebar>

      <AdminPageHeading
        title="組織"
        description="組織の行を押すと、所属するユーザーと設定を横に開きます。"
        action={<P_Organization_OpenModal_AddOrganization />}
      />
      <div className="mt-5">
        <F_Organizations_Table />
      </div>
    </>
  );
}
