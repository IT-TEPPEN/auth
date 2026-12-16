// GET /api/v3/apis (ADR-025, ADR-026). The identifier is the aud of the tokens for the API.
export type TApiScope = { name: string; description: string };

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
