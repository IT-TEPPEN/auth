// GET /api/v3/apis (ADR-025, ADR-026). The identifier is the aud of the tokens for the API.
// How an app gets a scope (ADR-026 §4). after_approval: once someone approves it (the owners of the
// app for its API, administrators for the auth app's own). on_request: as it is asked for.
// on_request_by_approved_app: as an app an administrator approved asks for it; after approval for
// another app.
export type TGrantPolicy = "after_approval" | "on_request" | "on_request_by_approved_app";

export type TApiScope = { name: string; description: string; grant_policy: TGrantPolicy };

// An administrator's approval of an API as a receiver of token grants (ADR-010 §1.3).
export type TTokenGrantReceiver = { authorization_details_types: string[]; approved_by: number; approved_at: string };

export type TApi = {
  id: string;
  // The app the API belongs to; null for the auth app's own API.
  app_id: string | null;
  identifier: string;
  name: string;
  description: string;
  scopes: TApiScope[];
  // The auth app's own API: kept by the server, nobody changes it.
  built_in: boolean;
  // null until an administrator approves the API. Absent while the server serves no token grants
  // (TOKEN_GRANTS_ENABLED=false), and in the auth app's own API.
  token_grant_receiver?: TTokenGrantReceiver | null;
  version: number;
  created_at: string;
  updated_at: string;
};

// What an owner enters for the API of their app.
export type TApiValues = {
  name: string;
  description: string;
  scopes: TApiScope[];
};

// The body of POST /api/v3/apis.
export type TNewApi = TApiValues & { app_id: string };

// The body of PATCH /api/v3/apis/{id}: scopes replace all the scopes.
export type TApiChange = TApiValues & { version: number };
