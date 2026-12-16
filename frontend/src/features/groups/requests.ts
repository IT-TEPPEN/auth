import useSWR from "swr";
import { getRequest, postRequest } from "../common/requests";
import { TGroup, TNewGroup } from "./types";

const groupsUrl = "/api/v3/groups";

// The groups the signed-in user is in; an admin gets every group.
export function useSWRGroups() {
  return useSWR<TGroup[]>(groupsUrl, (url: string) => getRequest<{ items: TGroup[] }>(url).then((res) => res.data.items));
}

export function useSWRGroup(id: string) {
  return useSWR<TGroup>(`${groupsUrl}/${encodeURIComponent(id)}`, (url: string) => getRequest<TGroup>(url).then((res) => res.data));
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
