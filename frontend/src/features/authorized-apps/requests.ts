import useSWR from "swr";
import { deleteRequest, getRequest } from "../common/requests";
import { TAuthorizedApp } from "./types";

const listUrl = "/api/v3/authorized-apps";

// "off" when the path is not there (UCM002): OIDC_ENABLED is off.
export function useSWRAuthorizedApps() {
  return useSWR<TAuthorizedApp[] | "off">(listUrl, (url: string) =>
    getRequest<{ items: TAuthorizedApp[] }>(url)
      .then((res): TAuthorizedApp[] | "off" => res.data.items)
      .catch((err): "off" => {
        const res = (err as { response?: { status?: number; data?: { code?: unknown } } })?.response;
        if (res?.status === 404 && res.data?.code === "UCM002") return "off";
        throw err;
      }),
  );
}

export function stopAuthorizedApp(id: string) {
  return deleteRequest(`${listUrl}/${encodeURIComponent(id)}`);
}
