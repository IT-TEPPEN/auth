import useSWR, { useSWRConfig } from "swr";
import { deleteRequest, getRequest, patchRequest, postRequest } from "../common/requests";
import { TApp, TAppChange, TNewApp } from "./types";

const appsUrl = "/api/v3/apps";
const appUrl = (id: string) => `${appsUrl}/${encodeURIComponent(id)}`;

// The apps the signed-in user owns; an admin gets every app.
export function useSWRApps() {
  return useSWR<TApp[]>(appsUrl, (url: string) => getRequest<{ items: TApp[] }>(url).then((res) => res.data.items));
}

export function useRefreshApps() {
  const { mutate } = useSWRConfig();
  return () => mutate(appsUrl);
}

export function useSWRApp(id: string) {
  return useSWR<TApp>(appUrl(id), (url: string) => getRequest<TApp>(url).then((res) => res.data));
}

export function createApp(body: TNewApp) {
  return postRequest<TNewApp, TApp>(appsUrl, body);
}

// version is the one the change was made on; the API refuses it if the app has changed since.
export function changeApp(id: string, body: TAppChange) {
  return patchRequest<TAppChange, TApp>(appUrl(id), body);
}

// Each change of the owners answers with the app after it.
export function addOwner(id: string, accountId: number) {
  return postRequest<{ account_id: number }, TApp>(`${appUrl(id)}/owners`, { account_id: accountId });
}

export function removeOwner(id: string, accountId: number) {
  return deleteRequest<TApp>(`${appUrl(id)}/owners/${accountId}`);
}

// Only an administrator stops an app and resumes it (ADR-026 §4).
export function stopApp(id: string) {
  return postRequest<undefined, undefined>(`${appUrl(id)}/stop`);
}

export function resumeApp(id: string) {
  return postRequest<undefined, undefined>(`${appUrl(id)}/resume`);
}
