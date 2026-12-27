// GET /api/v3/authorization-requests/{id}: what an app not approved by an administrator asks to
// receive (ADR-026 §5). owners are account IDs.
export type TAuthorizationRequest = {
  app: { id: string; name: string; owners: number[] };
  scopes: string[];
};
