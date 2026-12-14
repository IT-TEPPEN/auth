import { AdminPageHeading } from "../page-heading";
import F_Apis_Table from "@/features/apis/f-apis-table";

export default function ApisPage() {
  return (
    <>
      <AdminPageHeading
        title="API"
        description="トークンの受け手になる API と、そのスコープです。識別子がトークンの宛先（aud）になります。"
      />
      <div className="mt-5 mb-10">
        <F_Apis_Table />
      </div>
    </>
  );
}
