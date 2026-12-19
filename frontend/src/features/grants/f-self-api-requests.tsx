import { useSWRApis } from "@/features/apis/requests";
import F_Grants_OfApi from "./f-grants-of-api";

// The requests for the auth app's own API, which only admins decide on (ADR-026 §3).
export default function F_Grants_SelfApiRequests() {
  const { data: apis } = useSWRApis();
  const self = apis?.find((a) => a.built_in);
  if (!self) return <></>;
  return <F_Grants_OfApi apiId={self.id} />;
}
