// GET /api/v3/apps/{id}/grants and /api/v3/apis/{id}/grants (ADR-026 §3).
// delegated: the app calls the API for a signed-in person. system_user: as its system users.
export type TGrantMode = "delegated" | "system_user";

export type TGrantStatus = "requested" | "approved" | "rejected";

export type TGrant = {
  id: string;
  // The app that uses the scope.
  app: { id: string; name: string };
  api_id: string;
  scope: string;
  mode: TGrantMode;
  status: TGrantStatus;
  requested_by: number;
  requested_at: string;
  // null while requested.
  decided_by: number | null;
  decided_at: string | null;
};

// The body of POST /api/v3/apps/{id}/grants.
export type TNewGrant = { api_id: string; scope: string; mode: TGrantMode };
