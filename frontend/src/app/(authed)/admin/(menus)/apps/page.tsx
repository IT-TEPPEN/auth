import { AdminPageHeading } from "../page-heading";
import F_AppApprovals_Requests from "@/features/app-approvals/f-approval-requests";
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
        <F_AppApprovals_Requests />
      </div>
      <div className="mb-10">
        <F_Apps_AdminTable />
      </div>
      <div className="mb-10">
        <UI_Card_Section
          title="認証アプリ自身の API の申し込み"
          description="アプリが、認証アプリ自身の API を使いたいという申し込みです。API ごとに並べます。許すか断るのは管理者です。"
        >
          <F_Grants_SelfApiRequests />
        </UI_Card_Section>
      </div>
    </>
  );
}
