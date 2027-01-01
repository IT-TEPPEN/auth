// The usages of ADR-016 §5.
export type TSecretUsage = "mediated" | "system" | "shown";

// GET /api/v3/secrets/{id} (ADR-016). No answer carries a secret, nor the names of its fields.
export type TSecret = {
  id: string;
  group_id: string;
  kind: string;
  name: string;
  tags: string[];
  usage: TSecretUsage;
  attributes: Record<string, string>;
  status: "active" | "suspended";
  version: number;
  expires_at: string | null;
  // As the server tells it when it answers (ADR-016 §9): the screens do not know how near is near.
  expiry: "none" | "valid" | "expiring" | "expired";
  // How often the server rotates the secret by itself, and the day it will next; null if it does not.
  rotation_interval_days: number | null;
  next_rotation_at: string | null;
  // When the last rotation failed, until the secret is replaced.
  rotation_failed_at: string | null;
  // The groups it is shared with, oldest first (ADR-016 §7).
  shares: TSecretShare[];
  created_at: string;
  updated_at: string;
};

// An expired share stays until a manager removes it.
export type TSecretShare = {
  group_id: string;
  expires_at: string | null;
  created_at: string;
};

// GET /api/v3/secret-kinds: a kind and the fields it requires (ADR-016 §2). The API checks them; a
// form lays them out.
export type TSecretKindInfo = {
  kind: string;
  label: string;
  description: string;
  // The server can replace a secret of the kind where it is used (ADR-016 §9).
  rotatable: boolean;
  // null for a kind that takes any fields (generic).
  fields: { attributes: TSecretKindField[]; secrets: TSecretKindField[] } | null;
};

export type TSecretKindField = {
  name: string;
  label: string;
  required: boolean;
  format: "text" | "port" | "positive_integer" | "url" | "ssh_public_key" | "ssh_private_key";
  // The value to start with, the one recommended.
  initial: string | null;
  options: string[] | null;
  // Some of the options, separated by commas.
  multiple: boolean;
};

// The body of POST /api/v3/secrets.
export type TNewSecret = {
  group_id: string;
  kind: string;
  name: string;
  tags: string[];
  usage: TSecretUsage;
  attributes: Record<string, string>;
  secrets: Record<string, string>;
  expires_at: string | null;
};

// The body of POST /api/v3/secrets/{id}/versions.
export type TNewSecretVersion = Pick<TNewSecret, "secrets" | "expires_at">;

// The body of PUT /api/v3/secrets/{id}/shares/{group_id}.
export type TSecretShareChange = Pick<TSecretShare, "expires_at">;
