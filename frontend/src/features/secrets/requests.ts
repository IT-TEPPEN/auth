import useSWR, { useSWRConfig } from "swr";
import { deleteRequest, getRequest, patchRequest, postRequest } from "../common/requests";
import { TNewSecret, TNewSecretVersion, TSecret, TSecretUsage } from "./types";

const secretsUrl = "/api/v3/secrets";
const secretUrl = (id: string) => `${secretsUrl}/${encodeURIComponent(id)}`;

// The items of the groups the signed-in user is in (an admin gets every item), or of one group.
export function useSWRSecrets(groupId?: string) {
  const url = groupId ? `${secretsUrl}?group_id=${encodeURIComponent(groupId)}` : secretsUrl;
  return useSWR<TSecret[]>(url, (url: string) => getRequest<{ items: TSecret[] }>(url).then((res) => res.data.items));
}

export function useSWRSecret(id: string) {
  return useSWR<TSecret>(secretUrl(id), (url: string) => getRequest<TSecret>(url).then((res) => res.data));
}

// Every list and item read again, after any change.
export function useRefreshSecrets() {
  const { mutate } = useSWRConfig();
  return () => mutate((key) => typeof key === "string" && key.startsWith(secretsUrl));
}

export function registerSecret(body: TNewSecret) {
  return postRequest<TNewSecret, TSecret>(secretsUrl, body);
}

// Each change answers with the item after it.
export function replaceSecret(id: string, body: TNewSecretVersion) {
  return postRequest<TNewSecretVersion, TSecret>(`${secretUrl(id)}/versions`, body);
}

export function changeSecretUsage(id: string, usage: TSecretUsage) {
  return patchRequest<{ usage: TSecretUsage }, TSecret>(secretUrl(id), { usage });
}

export function setSecretActive(id: string, active: boolean) {
  return postRequest<undefined, TSecret>(`${secretUrl(id)}/${active ? "resume" : "suspend"}`);
}

export function deleteSecret(id: string) {
  return deleteRequest(secretUrl(id));
}
