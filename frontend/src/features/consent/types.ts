// GET /api/v3/authorization-requests/{id}: what an app not approved by an administrator asks to
// receive (ADR-026 §5). owners are account IDs.
export type TAuthorizationRequest = {
  app: { id: string; name: string; owners: number[] };
  scopes: string[]; // the auth app's own
  apis: TDescribedApi[];
};

// Another app's API with the scopes an app uses as the person; the API's owners write the descriptions.
export type TDescribedApi = {
  id: string;
  name: string;
  scopes: { name: string; description: string }[];
};
