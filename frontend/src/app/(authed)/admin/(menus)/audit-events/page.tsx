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
