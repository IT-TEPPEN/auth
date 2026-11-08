import { F_Ogp_SiteTable } from "@/features/ogp/site-table";
import F_FormAddSite from "./f-form-add-site";
import {
  P_Site_Modal,
  P_Site_OpenModal_Add,
} from "@/presentation/site/component";

export default function SiteSettingPage() {
  return (
    <>
      <P_Site_Modal
        contents={{
          add: <F_FormAddSite />,
        }}
      />

      <div className="flex justify-end">
        <P_Site_OpenModal_Add />
      </div>

      <div className="mt-3">
        <F_Ogp_SiteTable />
      </div>
    </>
  );
}
