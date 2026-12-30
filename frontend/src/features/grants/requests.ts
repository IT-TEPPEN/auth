import useSWR from "swr";
import { deleteRequest, getRequest, postRequest } from "../common/requests";
import { TGrant, TNewGrant } from "./types";

const appGrantsUrl = (appId: string) => `/api/v3/apps/${encodeURIComponent(appId)}/grants`;
const apiGrantsUrl = (apiId: string) => `/api/v3/apis/${encodeURIComponent(apiId)}/grants`;
const grantUrl = (id: string) => `/api/v3/grants/${encodeURIComponent(id)}`;
const items = (url: string) => getRequest<{ items: TGrant[] }>(url).then((res) => res.data.items);

// The scopes the app uses or asked for, oldest request first.
export function useSWRAppGrants(appId: string) {
  return useSWR<TGrant[]>(appGrantsUrl(appId), items);
}

// The apps that use or asked for the API's scopes, oldest request first. null asks for nothing.
export function useSWRApiGrants(apiId: string | null) {
  return useSWR<TGrant[]>(apiId === null ? null : apiGrantsUrl(apiId), items);
}

// Answers 201 with a new request, 200 with the one the app had (a rejected one is asked again).
export function requestGrant(appId: string, body: TNewGrant) {
  return postRequest<TNewGrant, TGrant>(appGrantsUrl(appId), body);
}

export function approveGrant(id: string) {
  return postRequest<undefined, TGrant>(`${grantUrl(id)}/approve`);
}

export function rejectGrant(id: string) {
  return postRequest<undefined, TGrant>(`${grantUrl(id)}/reject`);
}

export function revokeGrant(id: string) {
  return deleteRequest(grantUrl(id));
}
