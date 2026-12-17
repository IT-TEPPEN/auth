import useSWR, { useSWRConfig } from "swr";
import { deleteRequest, getRequest, patchRequest, postRequest } from "../common/requests";
import type { IResponseSystemUser, IResponseSystemUsers } from "@/infrastructure/system-user/interface";
import { TGroup, TGroupChange, TNewGroup } from "./types";

const groupsUrl = "/api/v3/groups";
const groupUrl = (id: string) => `${groupsUrl}/${encodeURIComponent(id)}`;

// The groups the signed-in user is in; an admin gets every group.
export function useSWRGroups() {
  return useSWR<TGroup[]>(groupsUrl, (url: string) => getRequest<{ items: TGroup[] }>(url).then((res) => res.data.items));
}

export function useRefreshGroups() {
  const { mutate } = useSWRConfig();
  return () => mutate(groupsUrl);
}

export function useSWRGroup(id: string) {
  return useSWR<TGroup>(groupUrl(id), (url: string) => getRequest<TGroup>(url).then((res) => res.data));
}

export function createGroup(body: TNewGroup) {
  return postRequest<TNewGroup, TGroup>(groupsUrl, body);
}

// With SECRETS_ENABLED off the server has no groups API, and /api/v3 answers an unknown path with
// UCM002; the screens then say that groups are not in use.
export function isGroupsSwitchedOff(err: unknown): boolean {
  const data = (err as { response?: { data?: { code?: unknown } } } | null)?.response?.data;
  return data?.code === "UCM002";
}

// version is the one the change was made on; the API refuses it if the group has changed since.
export function changeGroup(groupId: string, body: TGroupChange) {
  return patchRequest<TGroupChange, TGroup>(groupUrl(groupId), body);
}

export function deleteGroup(groupId: string) {
  return deleteRequest(groupUrl(groupId));
}

// Each change answers with the group after it.
export function addMember(groupId: string, accountId: number) {
  return postRequest<{ account_id: number }, TGroup>(`${groupUrl(groupId)}/members`, { account_id: accountId });
}

export function removeMember(groupId: string, accountId: number) {
  return deleteRequest<TGroup>(`${groupUrl(groupId)}/members/${accountId}`);
}

export function addManager(groupId: string, accountId: number) {
  return postRequest<{ account_id: number }, TGroup>(`${groupUrl(groupId)}/managers`, { account_id: accountId });
}

export function removeManager(groupId: string, accountId: number) {
  return deleteRequest<TGroup>(`${groupUrl(groupId)}/managers/${accountId}`);
}

export function addSystemUser(groupId: string, systemUserId: string) {
  return postRequest<{ system_user_id: string }, TGroup>(`${groupUrl(groupId)}/system-users`, { system_user_id: systemUserId });
}

export function removeSystemUser(groupId: string, systemUserId: string) {
  return deleteRequest<TGroup>(`${groupUrl(groupId)}/system-users/${encodeURIComponent(systemUserId)}`);
}

// Every system user with its managers, for their names and for which of them the user may put in.
export function useSWRSystemUsers() {
  return useSWR<IResponseSystemUser[]>("/api/v2/system-users", (url: string) =>
    getRequest<IResponseSystemUsers>(url).then((res) => res.data.system_users)
  );
}
