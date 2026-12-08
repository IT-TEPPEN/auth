import { AdminPageHeading } from "../page-heading";
import { useState } from "react";
import F_AuditEvents_Filter from "@/features/audit-events/f-audit-events-filter";
import F_AuditEvents_Table from "@/features/audit-events/f-audit-events-table";
import { downloadAuditEventsCsv } from "@/features/audit-events/requests";
import { TAuditEventFilter, emptyFilter } from "@/features/audit-events/types";

export default function AuditEventsPage() {
  const [filter, setFilter] = useState<TAuditEventFilter>(emptyFilter);
  const [exporting, setExporting] = useState(false);

  return (
    <>
      <AdminPageHeading title="監査ログ" description="誰が、いつ、何をしたかの記録です。条件で絞り込み、CSV に書き出せます。" />
      <div className="mt-5" />
      <F_AuditEvents_Filter
        onApply={setFilter}
        exporting={exporting}
        onExport={(f) => {
          setExporting(true);
          downloadAuditEventsCsv(f)
            .catch((err: Error) => alert(err.message))
            .finally(() => setExporting(false));
        }}
      />
      <div className="mt-5 mb-10">
        <F_AuditEvents_Table filter={filter} />
      </div>
    </>
  );
}
