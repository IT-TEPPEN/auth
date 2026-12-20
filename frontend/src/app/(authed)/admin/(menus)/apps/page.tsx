import { AdminPageHeading } from "../page-heading";
import F_AppApprovals_ByCode from "@/features/app-approvals/f-approval-by-code";
import F_Apps_AdminTable from "@/features/apps/f-apps-admin-table";
import F_Grants_SelfApiRequests from "@/features/grants/f-self-api-requests";
import { UI_Card_Section } from "@/ui/card";

export default function AdminAppsPage() {
  return (
    <>
      <AdminPageHeading
        title="アプリ"
        description="登録されているすべてのアプリと、その持ち主・API です。アプリ名を押すと開き、そこで変えられます。認証アプリ自身の API は、どのアプリにも属しません。"
      />
      <div className="mt-5 mb-10">
        <UI_Card_Section
          title="アプリの承認"
          description="アプリが申し込むと出る確認コードで、申し込みを開きます。アプリと送り元を確かめて、承認するか断ります。"
        >
          <F_AppApprovals_ByCode />
        </UI_Card_Section>
      </div>
      <div className="mb-10">
        <F_Apps_AdminTable />
      </div>
      <div className="mb-10">
        <UI_Card_Section
          title="認証アプリ自身の API の申し込み"
          description="アプリが、認証アプリのユーザー・組織・サイトの情報を読みたいという申し込みです。許すか断るのは管理者です。"
        >
          <F_Grants_SelfApiRequests />
        </UI_Card_Section>
      </div>
    </>
  );
}
