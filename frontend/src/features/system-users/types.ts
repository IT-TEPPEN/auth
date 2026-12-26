// GET /api/v3/system-users/{id} (ADR-026, ADR-013). managers are account IDs, smallest first.
export type TSystemUser = {
  id: string;
  // The app it belongs to, named for those who may not read the app.
  app: { id: string; name: string };
  name: string;
  created_by: number;
  managers: number[];
  is_active: boolean;
  version: number;
  created_at: string;
  updated_at: string;
  deleted_at: string | null;
  // The scopes given to it. in_effect is false while the app may not use the scope for system users.
  scopes: TAssignedScope[];
};

export type TAssignedScope = { api: { id: string; name: string }; scope: string; in_effect: boolean };

// GET /api/v3/system-users/{id}/assignable-scopes: what the app may use for system users now.
export type TAssignableScope = { api: { id: string; name: string }; scope: string; description: string };

// The body of POST /api/v3/system-users.
export type TNewSystemUser = {
  app_id: string;
  name: string;
};

// The body of PATCH /api/v3/system-users/{id}: only the fields sent change.
export type TSystemUserChange = {
  version: number;
  name?: string;
  is_active?: boolean;
  scopes?: { api_id: string; scope: string }[];
};
