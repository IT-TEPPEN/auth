// GET /api/v3/audit-events (docs/api/README.md, ADR-018). Empty values are null.
export type TAuditEvent = {
  id: number;
  occurred_at: string;
  actor_type: "user" | "system_user" | "anonymous" | "system";
  actor_id: string | null;
  actor_email: string | null;
  actor_name: string | null;
  action: string;
  target_type: string | null;
  target_id: string | null;
  target_email: string | null;
  target_name: string | null;
  result: "success" | "failure" | "denied";
  reason: string | null;
  ip: string | null;
  user_agent: string | null;
  request_id: string | null;
  trace_id: string | null;
  details: Record<string, unknown>;
};

export type TAuditEventPage = {
  items: TAuditEvent[];
  // Passed back as cursor for the next page; null on the last page. Never read or made here.
  next_cursor: string | null;
};

// The query parameters of GET /api/v3/audit-events, without the cursor. from and to are RFC 3339;
// from is included and to is not.
export type TAuditEventParams = Partial<
  Record<"from" | "to" | "actor_type" | "actor_id" | "action" | "target_type" | "target_id" | "result" | "app_id", string>
>;
