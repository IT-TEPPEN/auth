// GET /api/v3/apis (ADR-025, ADR-026). The identifier is the aud of the tokens for the API.
// What an owner enters for a scope.
export type TApiScopeValues = { name: string; description: string };

// approval_required: someone approves a grant of the scope to an app (ADR-026 §3): the owners of
// the app for its API, administrators for the auth app's own. Otherwise an app gets it on request.
export type TApiScope = TApiScopeValues & { approval_required: boolean };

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
  version: number;
  created_at: string;
  updated_at: string;
};

// What an owner enters for the API of their app.
export type TApiValues = {
  name: string;
  description: string;
  scopes: TApiScopeValues[];
};

// The body of POST /api/v3/apis.
export type TNewApi = TApiValues & { app_id: string };

// The body of PATCH /api/v3/apis/{id}: scopes replace all the scopes.
export type TApiChange = TApiValues & { version: number };
