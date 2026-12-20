import { TSecretKind } from "./kinds";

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

// The body of POST /api/v3/secrets.
export type TNewSecret = {
  group_id: string;
  kind: TSecretKind;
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
