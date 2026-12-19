// GET /api/v3/groups/{id} (ADR-022). members includes the managers; both are account IDs.
export type TGroup = {
  id: string;
  name: string;
  description: string;
  members: number[];
  managers: number[];
  system_users: string[];
  version: number;
  created_at: string;
  updated_at: string;
};

// The body of POST /api/v3/groups.
export type TNewGroup = {
  name: string;
  description: string;
};

// The body of PATCH /api/v3/groups/{id}.
export type TGroupChange = TNewGroup & { version: number };
