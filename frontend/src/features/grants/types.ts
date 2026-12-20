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
  // The policy that approved the grant without anyone; null otherwise.
  approved_by_policy: "on_request" | "on_request_by_approved_app" | null;
  // Whether the app may use the scope now: one approved because the app is approved stops while the
  // app's approval is withdrawn (ADR-026 §8).
  in_effect: boolean;
};

// The body of POST /api/v3/apps/{id}/grants.
export type TNewGrant = { api_id: string; scope: string; mode: TGrantMode };
