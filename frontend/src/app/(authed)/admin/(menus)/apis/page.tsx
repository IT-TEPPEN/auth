import { AdminPageHeading } from "../page-heading";
import F_Apis_Table from "@/features/apis/f-apis-table";

export default function ApisPage() {
  return (
    <>
      <AdminPageHeading
        title="API"
        description="認証アプリが出すトークンで呼ばれる API です。識別子がトークンの宛先（aud）、スコープがその API で許す範囲になります。"
      />
      <div className="mt-5 mb-10">
        <F_Apis_Table />
      </div>
    </>
  );
}
