import useSWR, { useSWRConfig } from "swr";
import { deleteRequest, getRequest, patchRequest, postRequest } from "../common/requests";
import { TAssignableScope, TNewSystemUser, TSystemUser, TSystemUserChange } from "./types";

const systemUsersUrl = "/api/v3/system-users";
const systemUserUrl = (id: string) => `${systemUsersUrl}/${encodeURIComponent(id)}`;

const fetchItems = (url: string) => getRequest<{ items: TSystemUser[] }>(url).then((res) => res.data.items);

// Every system user that is not deleted, of every app.
export function useSWRSystemUsers() {
  return useSWR<TSystemUser[]>(systemUsersUrl, fetchItems);
}

export function useSWRSystemUsersOfApp(appId: string) {
  return useSWR<TSystemUser[]>(`${systemUsersUrl}?app_id=${encodeURIComponent(appId)}`, fetchItems);
}

export function useSWRSystemUser(id: string) {
  return useSWR<TSystemUser>(systemUserUrl(id), (url: string) => getRequest<TSystemUser>(url).then((res) => res.data));
}

export function useSWRAssignableScopes(id: string) {
  return useSWR<TAssignableScope[]>(`${systemUserUrl(id)}/assignable-scopes`, (url: string) =>
    getRequest<{ items: TAssignableScope[] }>(url).then((res) => res.data.items),
  );
}

// Reads every list of system users again.
export function useRefreshSystemUsers() {
  const { mutate } = useSWRConfig();
  return () => mutate((key) => typeof key === "string" && key.startsWith(systemUsersUrl));
}

export function createSystemUser(body: TNewSystemUser) {
  return postRequest<TNewSystemUser, TSystemUser>(systemUsersUrl, body);
}

// version is the one the change was made on; the API refuses it if the system user has changed since.
export function changeSystemUser(id: string, body: TSystemUserChange) {
  return patchRequest<TSystemUserChange, TSystemUser>(systemUserUrl(id), body);
}

export function deleteSystemUser(id: string) {
  return deleteRequest<void>(systemUserUrl(id));
}

// Each change of the managers answers with the system user after it.
export function addManager(id: string, accountId: number) {
  return postRequest<{ account_id: number }, TSystemUser>(`${systemUserUrl(id)}/managers`, { account_id: accountId });
}

export function removeManager(id: string, accountId: number) {
  return deleteRequest<TSystemUser>(`${systemUserUrl(id)}/managers/${accountId}`);
}
