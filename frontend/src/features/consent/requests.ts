import useSWR from "swr";
import { getRequest, postRequest } from "../common/requests";
import { TAuthorizationRequest } from "./types";

const requestUrl = (id: string) => `/api/v3/authorization-requests/${encodeURIComponent(id)}`;

export function useSWRAuthorizationRequest(id: string) {
  return useSWR<TAuthorizationRequest>(id ? requestUrl(id) : null, (url: string) =>
    getRequest<TAuthorizationRequest>(url).then((res) => res.data),
  );
}

export function decideAuthorization(id: string, decision: "allow" | "refuse") {
  return postRequest<undefined, undefined>(`${requestUrl(id)}/${decision}`);
}

// The server goes on with the request: the app gets the code, or access_denied.
export function resumeAuthorization(id: string) {
  window.location.assign(`/oauth2/authorize/callback?id=${encodeURIComponent(id)}`);
}
