// An administrator's approval of the app, with the key it signs with (ADR-026 §8).
export type TAppApproval = {
  approved_by: number;
  approved_at: string;
  key_thumbprint: string;
  repository_url: string; // as the owner requested the approval
};

// GET /api/v3/apps/{id} (ADR-026 §1). owners are account IDs, smallest first.
export type TApp = {
  id: string;
  name: string;
  description: string;
  url: string; // "" for an app without one
  owners: number[];
  approval: TAppApproval | null;
  version: number;
  created_at: string;
  updated_at: string;
};

// The body of POST /api/v3/apps.
export type TNewApp = {
  name: string;
  description: string;
  url: string;
};

// The body of PATCH /api/v3/apps/{id}.
export type TAppChange = TNewApp & { version: number };
