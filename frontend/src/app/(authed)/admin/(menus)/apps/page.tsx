import { AdminPageHeading } from "../page-heading";
import F_Apps_AdminTable from "@/features/apps/f-apps-admin-table";

export default function AdminAppsPage() {
  return (
    <>
      <AdminPageHeading
        title="アプリ"
        description="登録されているすべてのアプリと、その持ち主・API です。アプリ名を押すと開き、そこで変えられます。認証アプリ自身の API は、どのアプリにも属しません。"
      />
      <div className="mt-5 mb-10">
        <F_Apps_AdminTable />
      </div>
    </>
  );
}
