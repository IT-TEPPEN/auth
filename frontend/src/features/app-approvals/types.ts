import { TApp } from "@/features/apps/types";

// "started": the app sent its key; no owner has requested the approval with it. "started" and
// "requested" stay after expires_at; the API then refuses to go on.
export type TAppRegistrationStatus = "started" | "requested" | "approved" | "rejected";

// GET /api/v3/app-registrations/{user_code}: a key an app wants to be approved with (ADR-026 §8).
// from is the IP address the app started it from.
export type TAppRegistration = {
  user_code: string;
  app: TApp;
  from: string;
  key_thumbprint: string;
  status: TAppRegistrationStatus;
  started_at: string;
  expires_at: string;
  repository_url: string | null;
  requested_by: number | null;
  requested_at: string | null;
  decided_by: number | null;
  decided_at: string | null;
};

// GET /api/v3/app-registrations: what an administrator can decide on, so requested and not expired.
export type TApprovalRequest = TAppRegistration & {
  status: "requested";
  repository_url: string;
  requested_by: number;
  requested_at: string;
};

// The body of POST /api/v3/app-registrations/{user_code}/request.
export type TNewApprovalRequest = { repository_url: string };
