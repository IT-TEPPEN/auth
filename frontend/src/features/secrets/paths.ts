import { TSecret } from "./types";

// An item opens beside its group (the groups screen); registering one too.
export const secretPath = (s: Pick<TSecret, "id" | "group_id">) => `/groups/${s.group_id}/secrets/${s.id}`;
export const newSecretPath = (groupId: string) => `/groups/${groupId}/secrets/new`;
