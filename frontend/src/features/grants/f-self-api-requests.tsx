import { useSWRApis } from "@/features/apis/requests";
import F_Grants_OfApi from "./f-grants-of-api";

// The requests for the auth app's own APIs, which only admins decide on (ADR-026 §3), API by API.
export default function F_Grants_SelfApiRequests() {
  const { data: apis } = useSWRApis();
  const selfApis = (apis ?? []).filter((a) => a.built_in);
  return (
    <div className="flex flex-col gap-6">
      {selfApis.map((api) => (
        <section key={api.id} aria-label={`${api.name}の申し込み`} className="flex flex-col gap-2">
          <h3 className="text-sm font-medium text-slate-700">{api.name}</h3>
          <F_Grants_OfApi apiId={api.id} />
        </section>
      ))}
    </div>
  );
}
