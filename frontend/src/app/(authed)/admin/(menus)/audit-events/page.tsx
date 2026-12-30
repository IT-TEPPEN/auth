import { useSearchParams } from "react-router";
import { AdminPageHeading } from "../page-heading";
import F_AuditEvents_Table from "@/features/audit-events/f-audit-events-table";

export default function AuditEventsPage() {
  const [query] = useSearchParams();
  return (
    <>
      <AdminPageHeading
        title="監査ログ"
        description="誰が、いつ、何をしたかの記録です。検索バーで絞り込み、CSV に書き出せます。操作は users: のようにコロンで終えると、そのリソースの操作すべてを探せます。"
      />
      <div className="mt-5 mb-10">
        <F_AuditEvents_Table appId={query.get("app_id")} />
      </div>
    </>
  );
}
