import { TApp } from "@/features/apps/types";

// "requested" stays after expires_at; the API then refuses to decide.
export type TAppRegistrationStatus = "requested" | "approved" | "rejected";

// GET /api/v3/app-registrations/{user_code}: what an app asked for, with the key it will sign with
// (ADR-026 §8). from is the IP address the request came from.
export type TAppRegistration = {
  user_code: string;
  app: TApp;
  from: string;
  key_thumbprint: string;
  status: TAppRegistrationStatus;
  requested_at: string;
  expires_at: string;
  decided_by: number | null;
  decided_at: string | null;
};
