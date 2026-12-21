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
};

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
};
