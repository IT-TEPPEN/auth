import { F_Ogp_SiteTable } from "@/features/ogp/site-table";
import { AdminPageHeading } from "../page-heading";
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

      <AdminPageHeading
        title="連携サイト"
        description="ホーム画面に並ぶ、この認証を使うサイトです。"
        action={<P_Site_OpenModal_Add />}
      />

      <div className="mt-5">
        <F_Ogp_SiteTable />
      </div>
    </>
  );
}
