import useSWR, { useSWRConfig } from "swr";
import { deleteRequest, getRequest, patchRequest, postRequest, putRequest } from "../common/requests";
import { TNewSecret, TNewSecretVersion, TSecret, TSecretKindInfo, TSecretShareChange, TSecretUsage } from "./types";

const secretsUrl = "/api/v3/secrets";
const secretUrl = (id: string) => `${secretsUrl}/${encodeURIComponent(id)}`;

// The items of the groups the signed-in user is in and those shared with them (an admin gets every
// item), or those of one group: the items its system users may use.
export function useSWRSecrets(groupId?: string) {
  const url = groupId ? `${secretsUrl}?group_id=${encodeURIComponent(groupId)}` : secretsUrl;
  return useSWR<TSecret[]>(url, (url: string) => getRequest<{ items: TSecret[] }>(url).then((res) => res.data.items));
}

// The kinds are defined in the server's code and change only with it.
export function useSWRSecretKinds() {
  return useSWR<TSecretKindInfo[]>("/api/v3/secret-kinds", (url: string) => getRequest<{ items: TSecretKindInfo[] }>(url).then((res) => res.data.items), {
    revalidateOnFocus: false,
  });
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

// The server makes the new secret, and puts it both where it is used and in the item.
export function rotateSecret(id: string) {
  return postRequest<undefined, TSecret>(`${secretUrl(id)}/rotate`);
}

export function changeSecretUsage(id: string, usage: TSecretUsage) {
  return patchRequest<{ usage: TSecretUsage }, TSecret>(secretUrl(id), { usage });
}

// null: the server does not rotate it by itself.
export function changeRotationInterval(id: string, days: number | null) {
  return putRequest<{ days: number | null }, TSecret>(`${secretUrl(id)}/rotation-interval`, { days });
}

export function setSecretActive(id: string, active: boolean) {
  return postRequest<undefined, TSecret>(`${secretUrl(id)}/${active ? "resume" : "suspend"}`);
}

export function deleteSecret(id: string) {
  return deleteRequest(secretUrl(id));
}

// Sharing again changes the expiry.
export function shareSecret(id: string, groupId: string, body: TSecretShareChange) {
  return putRequest<TSecretShareChange, TSecret>(`${secretUrl(id)}/shares/${encodeURIComponent(groupId)}`, body);
}

export function unshareSecret(id: string, groupId: string) {
  return deleteRequest<TSecret>(`${secretUrl(id)}/shares/${encodeURIComponent(groupId)}`);
}
