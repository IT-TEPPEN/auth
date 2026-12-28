import useSWR from "swr";
import {
  deleteRequest,
  getRequest,
  patchRequest,
  postRequest,
} from "../common/requests";
import {
  TClientSecret,
  TIssuedClientSecret,
  TSSOSettings,
  TSSOValues,
} from "./types";

const ssoUrl = (appId: string) =>
  `/api/v3/apps/${encodeURIComponent(appId)}/sso`;
const secretUrl = (appId: string, id: string) =>
  `${ssoUrl(appId)}/client-secrets/${encodeURIComponent(id)}`;

// What GET answers tells the server's switch apart (OIDC_ENABLED): "off" when the path is not there
// (UCM002), null when the app has no SSO settings yet (UCS001).
export type TSSOState = TSSOSettings | null | "off";

export function useSWRSSO(appId: string) {
  return useSWR<TSSOState>(ssoUrl(appId), (url: string) =>
    getRequest<TSSOSettings>(url)
      .then((res): TSSOState => res.data)
      .catch((err) => {
        const code = (
          err as { response?: { status?: number; data?: { code?: unknown } } }
        )?.response;
        if (code?.status === 404 && code.data?.code === "UCS001") return null;
        if (code?.status === 404 && code.data?.code === "UCM002") return "off";
        throw err;
      }),
  );
}

export function createSSO(appId: string, body: TSSOValues) {
  return postRequest<TSSOValues, TSSOSettings>(ssoUrl(appId), body);
}

// version is the one the change was made on; the lists sent replace the lists.
export function changeSSO(
  appId: string,
  body: TSSOValues & { version: number },
) {
  return patchRequest<TSSOValues & { version: number }, TSSOSettings>(
    ssoUrl(appId),
    body,
  );
}

export function issueClientSecret(
  appId: string,
  body: { name: string; expires_in_days: number },
) {
  return postRequest<
    { name: string; expires_in_days: number },
    TIssuedClientSecret
  >(`${ssoUrl(appId)}/client-secrets`, body);
}

export function setClientSecretActive(
  appId: string,
  id: string,
  active: boolean,
) {
  return patchRequest<{ active: boolean }, TClientSecret>(
    secretUrl(appId, id),
    { active },
  );
}

export function removeClientSecret(appId: string, id: string) {
  return deleteRequest(secretUrl(appId, id));
}
