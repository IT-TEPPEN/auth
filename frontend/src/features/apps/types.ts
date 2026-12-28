// An administrator's approval of the app, with the key it signs with (ADR-026 §8).
export type TAppApproval = {
  approved_by: number;
  approved_at: string;
  key_thumbprint: string;
  app_url: string; // where the key was taken from; "" if an owner pasted it
  repository_url: string; // as the owner requested the approval
};

// An owner's last request for the approval, unless it was approved. It stays after expires_at; the API
// then refuses to decide on it.
export type TAppApprovalRequest = {
  id: string;
  key_thumbprint: string;
  app_url: string; // as in TAppApproval
  repository_url: string;
  requested_by: number;
  requested_at: string;
  expires_at: string;
  rejected_by: number | null;
  rejected_at: string | null;
};

// GET /api/v3/apps/{id} (ADR-026 §1). owners are account IDs, smallest first.
export type TApp = {
  id: string;
  name: string;
  description: string;
  url: string; // "" for an app without one
  owners: number[];
  approval: TAppApproval | null;
  approval_request: TAppApprovalRequest | null;
  // An administrator stopped the app: every token of it is refused (ADR-026 §4).
  stopped: { stopped_by: number; stopped_at: string } | null;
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
