// GET /api/v3/apps/{id} (ADR-026 §1). owners are account IDs, smallest first.
export type TApp = {
  id: string;
  name: string;
  description: string;
  owners: number[];
  version: number;
  created_at: string;
  updated_at: string;
};

// The body of POST /api/v3/apps.
export type TNewApp = {
  name: string;
  description: string;
};

// The body of PATCH /api/v3/apps/{id}.
export type TAppChange = TNewApp & { version: number };
