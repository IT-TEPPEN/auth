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

      <div className="flex justify-end">
        <P_Organization_OpenModal_AddOrganization />
      </div>
      <div className="mt-3">
        <F_Organizations_Table />
      </div>
    </>
  );
}
