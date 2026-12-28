// GET /api/v3/authorized-apps: an app that can act for the person signed in (ADR-026 §5).
export type TAuthorizedApp = {
  app: { id: string; name: string; approved: boolean; stopped: boolean };
  consented: boolean;
  scopes: string[];
  last_used_at: string | null;
};
