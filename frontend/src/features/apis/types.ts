// GET /api/v3/apis (ADR-025). The identifier is the aud of the tokens for the API.
export type TApiScope = { name: string; description: string };

export type TApi = {
  id: string;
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

// The body of POST /api/v3/apis.
export type TRegisterApi = {
  identifier: string;
  name: string;
  description: string;
  scopes: TApiScope[];
};
