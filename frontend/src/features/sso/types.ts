// GET /api/v3/apps/{id}/sso (ADR-010 §1.1). The client_id is the app's ID.
export type TClientType = "confidential" | "public";

export type TClientSecret = {
  id: string;
  name: string;
  active: boolean;
  created_by: number;
  created_at: string;
  expires_at: string;
};

export type TSSOSettings = {
  client_id: string;
  client_type: TClientType;
  redirect_uris: string[];
  post_logout_redirect_uris: string[];
  client_secrets: TClientSecret[];
  version: number;
  created_at: string;
  updated_at: string;
};

export type TSSOValues = {
  client_type: TClientType;
  redirect_uris: string[];
  post_logout_redirect_uris: string[];
};

// The answer of issuing one: the value is shown this once.
export type TIssuedClientSecret = TClientSecret & { value: string };
