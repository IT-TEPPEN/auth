import { TApp, TAppApprovalRequest } from "@/features/apps/types";

// GET /api/v3/approval-requests: the apps an administrator can decide on (ADR-026 §8).
export type TRequestingApp = TApp & { approval_request: TAppApprovalRequest };

// The body of POST /api/v3/apps/{id}/approval-requests. public_key (a JWK) only for an app without a
// URL: the auth app takes the key from the URL itself.
export type TNewApprovalRequest = { repository_url: string; public_key?: string };
