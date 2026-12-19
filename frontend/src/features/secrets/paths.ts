import { TSecret } from "./types";

// An item opens beside a group (the groups screen): its own, or one it is shared with.
export const secretPath = (s: Pick<TSecret, "id">, groupId: string) => `/groups/${groupId}/secrets/${s.id}`;
export const newSecretPath = (groupId: string) => `/groups/${groupId}/secrets/new`;

// The group of the user's to open an item in: its own if the user is in it, else one it is shared with.
export const groupToOpenIn = (s: Pick<TSecret, "group_id" | "shares">, myGroupIds: string[]) =>
  myGroupIds.includes(s.group_id) ? s.group_id : (s.shares.find((x) => myGroupIds.includes(x.group_id))?.group_id ?? s.group_id);
