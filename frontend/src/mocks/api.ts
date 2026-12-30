// A fake /api for working on the screens without the server: npm run dev:mock, the unit tests
// and the Playwright mock project all use it. It starts from fixtures.json, which was recorded
// from the real API, and keeps changes in memory (until the page is reloaded).
import type { TDescribedApi } from "@/features/consent/types";
import type { TTokenGrantReceiver } from "@/features/apis/types";
import type { TApp, TAppApprovalRequest } from "@/features/apps/types";
import fixtures from "./fixtures.json";

export type MockRole = "admin" | "user" | "anonymous" | "unverified" | "uninitialized";
export const mockRoles: MockRole[] = ["admin", "user", "anonymous", "unverified", "uninitialized"];

// text is a body that is not JSON (the CSV file), sent with headers.
export type MockResponse = { status: number; body?: unknown; text?: string; headers?: Record<string, string> };
type Json = Record<string, unknown>;
// A secret item as the API answers it; the recorded ones are narrower than what can be registered.
type Share = { group_id: string; expires_at: string | null; created_at: string };
type Secret = Omit<(typeof fixtures)["secrets"]["items"][number], "attributes" | "expires_at" | "shares"> & {
  attributes: Record<string, string | undefined>;
  expires_at: string | null;
  shares: Share[];
};
type Grant = Omit<(typeof fixtures)["grants"]["items"][number], "decided_by" | "decided_at" | "approved_by_policy"> & {
  decided_by: number | null;
  decided_at: string | null;
  approved_by_policy: string | null;
};
type Fixtures = Omit<typeof fixtures, "secrets" | "grants" | "apps"> & { apps: { items: TApp[] }; secrets: { items: Secret[] }; grants: { items: Grant[] } };
type Handler = (req: { query: URLSearchParams; params: string[]; body: Json }) => MockResponse;

const clone = <T>(v: T): T => JSON.parse(JSON.stringify(v));
const ok = (body: unknown, status = 200): MockResponse => ({ status, body });
const noContent: MockResponse = { status: 204 };
const notFound = (detail = "Not Found"): MockResponse => ({ status: 404, body: { detail } });
// The error shape of /api/v3 (RFC 9457, ADR-018).
const problem = (status: number, code: string, detail: string): MockResponse => ({
  status,
  body: { type: "about:blank", title: "", status, code, detail, request_id: "mock-request" },
  headers: { "Content-Type": "application/problem+json" },
});
// Input errors of /api/v3: 400 UCM001 with one entry per invalid field.
type InputError = { field: string; code: string; message: string };
const inputProblem = (errors: InputError[]): MockResponse | null => {
  if (!errors.length) return null;
  const res = problem(400, "UCM001", "入力に誤りがあります。");
  return { ...res, body: { ...(res.body as Json), errors: errors.map((e) => ({ in: "body", ...e })) } };
};
const required = (field: string): InputError => ({ field, code: "too_short", message: "入力してください。" });
// Validation errors in the API's shape (400, one entry per invalid field, Japanese message).
type FieldError = { msg: string; name: string; type: string };
const tooShort = (name: string, min: number): FieldError => ({ msg: `${min}文字以上で入力してください。`, name, type: "string_too_short" });
const invalid = (errors: FieldError[]): MockResponse | null => (errors.length ? { status: 400, body: { detail: errors } } : null);

// As the API: employee number and names are required (surrounding spaces do not count); the PHS
// number is optional (null or absent), but when sent it is exactly 4 characters.
const userInfoErrors = (body: Record<string, unknown>): MockResponse | null =>
  invalid([
    ...(["employee_num", "last_name", "first_name"] as const)
      .filter((f) => String(body[f] ?? "").trim() === "")
      .map((f) => tooShort(f, 1)),
    ...(body.phs_number == null || String(body.phs_number).length === 4 ? [] : [tooShort("phs_number", 4)]),
  ]);
// The checks of POST /api/v3/groups (ADR-022).
const groupInputErrors = (body: Json): MockResponse | null => {
  const errors: InputError[] = [];
  const name = String(body.name ?? "");
  if (!name) errors.push(required("name"));
  else if ([...name].length > 100) errors.push({ field: "name", code: "too_long", message: "100 文字までにしてください。" });
  if ([...String(body.description ?? "")].length > 500) {
    errors.push({ field: "description", code: "too_long", message: "500 文字までにしてください。" });
  }
  return inputProblem(errors);
};
// The checks of /api/v3/apps and /api/v3/apis (ADR-025, ADR-026); absent fields are not checked.
const tooLong = (field: string, max: number): InputError => ({ field, code: "too_long", message: `${max} 文字までにしてください。` });
const nameErrors = (body: Json, max: number): InputError[] => {
  if (!("name" in body)) return [];
  const name = String(body.name ?? "");
  return !name ? [required("name")] : [...name].length > max ? [tooLong("name", max)] : [];
};
const descriptionErrors = (field: string, value: unknown): InputError[] =>
  [...String(value ?? "")].length > 200 ? [tooLong(field, 200)] : [];
const urlErrors = (value: unknown): InputError[] => {
  const url = String(value ?? "");
  if (!url) return [];
  if ([...url].length > 500) return [tooLong("url", 500)];
  return /^https:\/\/[^/?#@\s]+(\/[^?#]*)?$/.test(url)
    ? []
    : [{ field: "url", code: "invalid_format", message: "https:// で始まる URL にしてください。ユーザー名・?・# は付けません。" }];
};
const appUrlOf = (value: unknown) => String(value ?? "").replace(/\/+$/, "");
const appInputErrors = (body: Json): MockResponse | null =>
  inputProblem([...nameErrors(body, 64), ...descriptionErrors("description", body.description), ...urlErrors(body.url)]);
const apiInputErrors = (body: Json): MockResponse | null => {
  const errors = [...nameErrors(body, 64), ...descriptionErrors("description", body.description)];
  const seen = new Set<string>();
  ((body.scopes ?? []) as Json[]).forEach((scope, i) => {
    const field = `scopes.${i}`;
    const name = String(scope.name ?? "");
    if (!name) errors.push(required(`${field}.name`));
    else if (!/^[a-z][a-z0-9_.:-]*$/.test(name)) {
      errors.push({ field: `${field}.name`, code: "invalid_format", message: "英小文字で始め、英小文字・数字・_ . - : だけにしてください。" });
    } else if (seen.has(name)) errors.push({ field: `${field}.name`, code: "duplicate", message: "同じ名前のスコープがあります。" });
    seen.add(name);
    errors.push(...descriptionErrors(`${field}.description`, scope.description));
  });
  return inputProblem(errors);
};
// The checks of /api/v3/apps/{id}/sso (ADR-010 §1.1); absent lists are not checked.
const uriListErrors = (field: string, value: unknown, min: number): InputError[] => {
  if (value === undefined) return min > 0 ? [{ field, code: "too_short", message: "1 つ以上入れてください。" }] : [];
  const uris = (value ?? []) as string[];
  if (uris.length < min) return [{ field, code: "too_short", message: "1 つ以上入れてください。" }];
  if (uris.length > 10) return [{ field, code: "too_long", message: "10 個までにしてください。" }];
  return uris.flatMap((u, i): InputError[] =>
    !/^https?:\/\/[^/?#\s]+[^#\s]*$/.test(u)
      ? [{ field: `${field}.${i}`, code: "invalid_format", message: "https:// か http:// で始まる URL にしてください。# は付けません。" }]
      : uris.indexOf(u) < i
        ? [{ field: `${field}.${i}`, code: "duplicate", message: "同じ URL があります。" }]
        : []
  );
};
const ssoInputErrors = (body: Json, creating: boolean): MockResponse | null => {
  const errors: InputError[] = [];
  if ((creating || body.client_type != null) && !["confidential", "public"].includes(String(body.client_type))) {
    errors.push({ field: "client_type", code: "invalid_format", message: "confidential か public にしてください。" });
  }
  errors.push(...uriListErrors("redirect_uris", body.redirect_uris, creating ? 1 : 0));
  errors.push(...uriListErrors("post_logout_redirect_uris", body.post_logout_redirect_uris, 0));
  return inputProblem(errors);
};

// The checks of /api/v3/secrets (ADR-016); the values of the secrets never appear in an error.
const fieldName = /^[a-z][a-z0-9_]{0,63}$/;
const usages = ["mediated", "system", "shown"];
const notOneOf = (field: string): InputError => ({ field, code: "not_one_of", message: "選べる値のどれかにしてください。" });
const fieldsErrors = (field: string, fields: Json, needsOne: boolean): InputError[] => {
  const names = Object.keys(fields).sort();
  const errors: InputError[] = needsOne && names.length === 0 ? [required(field)] : [];
  for (const name of names) {
    if (!fieldName.test(name)) errors.push({ field: `${field}.${name}`, code: "invalid_format", message: "形式が正しくありません。" });
    else if (needsOne && String(fields[name] ?? "") === "") errors.push(required(`${field}.${name}`));
  }
  return errors;
};
// The kinds as the API answers them; their fields are checked as the API checks them.
type KindField = { name: string; required: boolean; format: string; options: string[] | null; multiple: boolean };
const kindFields = (kind: string): { attributes: KindField[]; secrets: KindField[] } | null | undefined =>
  fixtures.secretKinds.items.find((k) => k.kind === kind)?.fields;
const decimal = /^[1-9][0-9]*$/;
const formats: Record<string, (v: string) => boolean> = {
  text: () => true,
  port: (v) => decimal.test(v) && Number(v) <= 65535,
  positive_integer: (v) => decimal.test(v),
  url: (v) => /^https?:\/\/[^/?#@]+(\/[^?#]*)?$/.test(v),
  ssh_public_key: (v) => /^\S+ [A-Za-z0-9+/]+=*( .*)?$/.test(v.trim()),
  // The API opens the key; the mock only looks at it.
  ssh_private_key: (v) => v.startsWith("-----BEGIN "),
};
// The value to keep, or the error; the options of a multiple field are kept in their order.
const fieldValue = (field: string, f: KindField, value: string): string | InputError => {
  if (f.multiple && f.options) {
    const chosen = value.split(",").map((o) => o.trim());
    if (chosen.some((o) => !f.options!.includes(o))) return notOneOf(field);
    if (new Set(chosen).size !== chosen.length) return { field, code: "duplicate", message: "同じ値が 2 回あります。" };
    return f.options.filter((o) => chosen.includes(o)).join(",");
  }
  if (f.options && !f.options.includes(value)) return notOneOf(field);
  if (!formats[f.format](value)) return { field, code: "invalid_format", message: "形式が正しくありません。" };
  // A public key is kept without the comment after it.
  return f.format === "ssh_public_key" ? value.trim().split(/\s+/).slice(0, 2).join(" ") : value;
};
// The errors of a kind's fields, and the fields as they are kept.
const kindList = (list: string, fields: KindField[], given: Json): { errors: InputError[]; kept: Record<string, string> } => {
  const errors: InputError[] = [];
  const kept: Record<string, string> = {};
  for (const f of fields) {
    const value = String(given[f.name] ?? "");
    if (value === "") {
      if (f.required) errors.push(required(`${list}.${f.name}`));
      continue;
    }
    const answer = fieldValue(`${list}.${f.name}`, f, value);
    if (typeof answer === "string") kept[f.name] = answer;
    else errors.push(answer);
  }
  errors.push(...Object.keys(given).filter((n) => !fields.some((f) => f.name === n)).map((n) => notOneOf(`${list}.${n}`)));
  return { errors, kept };
};
const kindListErrors = (list: string, fields: KindField[], given: Json): InputError[] => kindList(list, fields, given).errors;
// The attributes as the API keeps them.
const keptAttributes = (kind: string, attributes: Record<string, string>): Record<string, string> => {
  const fields = kindFields(kind);
  return fields ? kindList("attributes", fields.attributes, attributes).kept : attributes;
};
const kindSecretsErrors = (kind: string, secrets: Json): InputError[] => {
  const fields = kindFields(kind);
  return fields ? kindListErrors("secrets", fields.secrets, secrets) : [];
};
const kindAttributesErrors = (kind: string, attributes: Json): InputError[] => {
  const fields = kindFields(kind);
  return fields ? kindListErrors("attributes", fields.attributes, attributes) : [];
};
const secretInputErrors = (body: Json): MockResponse | null => {
  const errors: InputError[] = [];
  const kind = String(body.kind);
  if (kindFields(kind) === undefined) errors.push(notOneOf("kind"));
  const name = String(body.name ?? "");
  if (!name) errors.push(required("name"));
  else if ([...name].length > 100) errors.push(tooLong("name", 100));
  const tags = (body.tags ?? []) as string[];
  if (tags.length > 10) errors.push({ field: "tags", code: "too_long", message: "10 個までにしてください。" });
  tags.forEach((tag, i) => {
    if (!tag) errors.push(required(`tags.${i}`));
    else if ([...tag].length > 50) errors.push(tooLong(`tags.${i}`, 50));
    else if (tags.indexOf(tag) < i) errors.push({ field: `tags.${i}`, code: "duplicate", message: "同じ値が 2 回あります。" });
  });
  if (!usages.includes(String(body.usage))) errors.push(notOneOf("usage"));
  errors.push(...fieldsErrors("attributes", (body.attributes ?? {}) as Json, false));
  errors.push(...fieldsErrors("secrets", (body.secrets ?? {}) as Json, true));
  errors.push(...kindAttributesErrors(kind, (body.attributes ?? {}) as Json), ...kindSecretsErrors(kind, (body.secrets ?? {}) as Json));
  return inputProblem(errors);
};
const now = () => new Date().toISOString().replace(/\.\d+Z$/, "Z");
// Smaller than the API's 100, so that the fixtures have a second page.
export const mockAuditPageSize = 3;

const inAWeek = () => new Date(Date.now() + 7 * 24 * 60 * 60_000).toISOString().replace(/\.\d+Z$/, "Z");

function isPublicJWK(text: string): boolean {
  try {
    const key = JSON.parse(text);
    return typeof key?.kty === "string" && !("d" in key);
  } catch {
    return false;
  }
}

// The server's switches (config): off, their paths are not there.
export type MockSwitches = { secretsEnabled: boolean; oidcEnabled?: boolean; tokenGrantsEnabled?: boolean };

type TMockSSO = {
  client_id: string; client_type: string; redirect_uris: string[]; post_logout_redirect_uris: string[]; version: number;
  created_at: string; updated_at: string;
  client_secrets: { id: string; name: string; active: boolean; created_by: number; created_at: string; expires_at: string }[];
};

type MockAuthorizationRequest = { id: string; app_id: string; scopes: string[]; apis: TDescribedApi[]; open: boolean };

const expensesApi: TDescribedApi = {
  id: "api-mockExp01", name: "経費精算",
  scopes: [{ name: "expenses:read", description: "あなたの経費の明細を読む" }, { name: "expenses:submit", description: "あなたの名前で経費を申請する" }],
};
const stockApi: TDescribedApi = { id: "api-mockStk01", name: "在庫管理", scopes: [{ name: "items:read", description: "" }] };

export class MockApi {
  role: MockRole;
  private fx: Fixtures;
  private switches: MockSwitches;
  private nextId = 1000;
  // The authorization requests the consent screen shows (ADR-026 §5): open until allowed or refused.
  private authorizationRequests: MockAuthorizationRequest[] = [
    { id: "mock-request-1", app_id: "app-a1b2c3d4", scopes: ["email", "openid", "profile", "own-organization:read"], apis: [expensesApi, stockApi], open: true },
    { id: "mock-request-2", app_id: "app-mockMon01", scopes: ["offline_access", "openid"], apis: [], open: true },
  ];
  // The apps that can act for the person signed in (ADR-026 §5).
  private authorizedApps: { app_id: string; consented: boolean; scopes: string[]; apis: TDescribedApi[]; last_used_at: string | null }[] = [
    { app_id: "app-a1b2c3d4", consented: true, scopes: ["email", "openid", "profile"], apis: [expensesApi, stockApi], last_used_at: now() },
    { app_id: "app-mockExp01", consented: false, scopes: ["openid", "profile"], apis: [], last_used_at: "2026-12-20T09:00:00Z" },
    { app_id: "app-mockMon01", consented: true, scopes: ["offline_access", "openid"], apis: [], last_used_at: null },
  ];
  private routes: [string, RegExp, Handler][];
  // The SSO settings of the apps (ADR-010 §1.1), by app ID.
  private sso: Record<string, TMockSSO> = {
    "app-a1b2c3d4": {
      client_id: "app-a1b2c3d4", client_type: "confidential", redirect_uris: ["https://wiki.example.com/oidc/callback"],
      post_logout_redirect_uris: [], version: 1, created_at: now(), updated_at: now(),
      client_secrets: [{ id: "cs-mock1", name: "本番", active: true, created_by: 2, created_at: now(), expires_at: inAWeek() }],
    },
  };

  constructor(role: MockRole = "admin", switches: MockSwitches = { secretsEnabled: true }) {
    this.role = role;
    this.switches = switches;
    this.fx = clone<Fixtures>(fixtures);
    // The requests wait, whenever the mock starts.
    for (const a of this.fx.apps.items) {
      if (a.approval_request) Object.assign(a.approval_request, { requested_at: now(), expires_at: inAWeek() });
    }
    this.routes = this.buildRoutes();
  }

  handle(method: string, url: string, body?: unknown): MockResponse {
    const u = new URL(url, "http://localhost");
    for (const [m, re, fn] of this.routes) {
      const match = method.toUpperCase() === m ? u.pathname.match(re) : null;
      if (match) return fn({ query: u.searchParams, params: match.slice(1), body: (body ?? {}) as Json });
    }
    return notFound();
  }

  private openAuthorizationRequest(id: string, then: (r: MockAuthorizationRequest) => MockResponse) {
    const r = this.authorizationRequests.find((x) => x.id === id && x.open);
    return r ? then(r) : problem(404, "UAZ001", "サインインの要求の期限が切れたか、もう使われました。アプリからやり直してください。");
  }

  // The filters of the API, without the period.
  private auditEvents(query: URLSearchParams) {
    const action = query.get("action") ?? "";
    return this.fx.auditEvents.filter((e) =>
      (!action || (action.endsWith(":") ? e.action.startsWith(action) : e.action === action)) &&
      (["actor_type", "actor_id", "target_type", "target_id", "result"] as const).every(
        (k) => !query.get(k) || e[k] === query.get(k)
      )
    );
  }

  private signedIn(): MockResponse | null {
    return this.role === "anonymous" ? { status: 401, body: { detail: "[UTK102] トークンがありません。" } } : null;
  }

  private claims() {
    const c: Json = clone(this.role === "admin" ? this.fx.signInAdmin : this.fx.signInUser);
    if (this.role === "unverified") c.validated = false;
    if (this.role === "uninitialized") {
      Object.assign(c, { initialized: false, employee_num: null, last_name: null, first_name: null, name: null });
    }
    return c;
  }

  private buildRoutes(): [string, RegExp, Handler][] {
    const fx = this.fx;
    const auth = (h: Handler): Handler => (req) => this.signedIn() ?? h(req);
    // Off, /api/v3 answers as for any path it does not have.
    const secrets = (h: Handler): Handler =>
      this.switches.secretsEnabled ? auth(h) : () => problem(404, "UCM002", "API が見つかりません。");
    type SystemUser = Fixtures["systemUsers"]["items"][number];
    const systemUser = (id: string): SystemUser | undefined => fx.systemUsers.items.find((s) => s.id === id);
    const liveSystemUsers = () => fx.systemUsers.items.filter((s) => s.deleted_at === null);
    const managers = (s: SystemUser) => s.managers;
    const isActive = (userId: number) =>
      userId === Number(fx.signInAdmin.id) || fx.users.some((u) => u.id === userId && u.status === "active");
    const setActive = (s: SystemUser, active: boolean) => {
      if (s.is_active === active) return;
      Object.assign(s, { is_active: active, version: s.version + 1, updated_at: now() });
    };
    type App = Fixtures["apps"]["items"][number];
    type Api = Fixtures["apis"]["items"][number] & { token_grant_receiver?: TTokenGrantReceiver | null };
    const apiAnswer = (api: Api): Api =>
      this.switches.tokenGrantsEnabled && !api.built_in ? { ...api, token_grant_receiver: api.token_grant_receiver ?? null } : api;
    // As the API: who may change an app, then the change itself; a change answers with the app.
    const ownsApp = (a: App) => this.role === "admin" || a.owners.includes(Number(this.claims().id));
    const tokenGrants = (h: Handler): Handler =>
      this.switches.tokenGrantsEnabled ? auth(h) : () => problem(404, "UCM002", "API が見つかりません。");
    const oidc = (h: Handler): Handler =>
      this.switches.oidcEnabled ?? true ? auth(h) : () => problem(404, "UCM002", "API が見つかりません。");
    // The app's settings to see (or change), after the checks of the API.
    const ssoOf = (id: string, changing: boolean, then: (s: TMockSSO) => MockResponse): MockResponse => {
      const a = fx.apps.items.find((x) => x.id === id);
      if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
      if (!ownsApp(a)) return changing ? problem(403, "UCS002", "このアプリの SSO の設定を変える権限がありません。") : problem(403, "UCA002", "このアプリを見る権限がありません。");
      const s = this.sso[id];
      return s ? then(s) : problem(404, "UCS001", "このアプリには SSO の設定がありません。");
    };
    const changeApp = (id: string, change: (a: App) => MockResponse | null): MockResponse => {
      const a = fx.apps.items.find((x) => x.id === id);
      if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
      if (!ownsApp(a)) return problem(403, "UCA003", "このアプリを変える権限がありません。");
      const draft = clone(a);
      const refused = change(draft);
      if (refused) return refused;
      Object.assign(a, draft, { version: a.version + 1, updated_at: now() });
      return ok(a);
    };
    // As the API: an admin decides on the request they read, while it waits.
    const decide = (id: string, requestId: string, change: (a: App, r: TAppApprovalRequest, me: number) => void): MockResponse => {
      if (this.role !== "admin") return problem(403, "UAR002", "アプリを承認する権限がありません。");
      const a = fx.apps.items.find((x) => x.id === id);
      if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
      const r = a.approval_request;
      if (r?.id !== requestId) return problem(404, "UAR001", "その申し込みはありません。もう決まったか、新しい申し込みに変わりました。");
      if (r.rejected_at) return problem(409, "UAR003", "この申し込みは、もう断られています。");
      if (new Date(r.expires_at) <= new Date()) return problem(409, "UAR004", "この申し込みは期限が切れました。申し込み直してください。");
      change(a, r, Number(this.claims().id));
      return ok(a);
    };
    // Admins decide on every API; the owners of the API's app on its API, but not on the auth app's own.
    const decidesOn = (api: Api) => {
      if (this.role === "admin") return true;
      const a = fx.apps.items.find((x) => x.id === api.app_id);
      return !!a && a.owners.includes(Number(this.claims().id));
    };
    // As the API: a grant approved because its app is approved is in effect while the app stays so.
    const grantBody = (g: Grant) => ({
      ...g,
      in_effect: g.status === "approved" &&
        (g.approved_by_policy !== "on_request_by_approved_app" || !!fx.apps.items.find((a) => a.id === g.app.id)?.approval),
    });
    // The policy that would approve app's request for scope as it is made; null if someone has to.
    const approvingPolicy = (api: Api, scope: string, app: App) => {
      const policy = api.scopes.find((x) => x.name === scope)!.grant_policy;
      return policy === "on_request" || (policy === "on_request_by_approved_app" && app.approval) ? policy : null;
    };
    const decideGrant = (id: string, decide: (g: Grant) => MockResponse | null): MockResponse => {
      const g = fx.grants.items.find((x) => x.id === id);
      if (!g) return problem(404, "UAG001", "指定された許可はありません。");
      const api = fx.apis.items.find((x) => x.id === g.api_id);
      if (!api || !decidesOn(api)) return problem(403, "UAG005", "この申し込みを許すか断る権限がありません。");
      return decide(g) ?? ok(grantBody(g));
    };
    const scopesOf = (body: Json) =>
      ((body.scopes ?? []) as Json[]).map((x) => ({ name: String(x.name), description: String(x.description ?? ""), grant_policy: String(x.grant_policy ?? "after_approval") }));
    type Group = Fixtures["groups"]["items"][number];
    // As the API: who may change a group, then the change itself; a change answers with the group.
    // allowed names who else may make it: the account that leaves, or "anyone" (a system user's manager).
    const changeGroup = (id: string, change: (g: Group) => MockResponse | null, allowed?: number | "anyone"): MockResponse => {
      const g = fx.groups.items.find((x) => x.id === id);
      if (!g) return problem(404, "UGR001", "指定されたグループはありません。");
      const me = Number(this.claims().id);
      if (this.role !== "admin" && !g.managers.includes(me) && allowed !== "anyone" && allowed !== me) {
        return problem(403, "UGR003", "このグループを変える権限がありません。");
      }
      const draft = clone(g);
      const refused = change(draft);
      if (refused) return refused;
      Object.assign(g, draft);
      return ok(g);
    };
    // As the API (ADR-016 §4): admins, and the people of the item's group with at least the role.
    const inGroup = (groupId: string, least: "members" | "managers") => {
      const g = fx.groups.items.find((x) => x.id === groupId);
      return this.role === "admin" || (!!g && g[least].includes(Number(this.claims().id)));
    };
    // The people of the groups it is shared with read it too, expired shares included (ADR-016 §7).
    const readsSecret = (s: Secret) => inGroup(s.group_id, "members") || s.shares.some((x) => inGroup(x.group_id, "members"));
    const expired = (at: unknown) => at != null && new Date(String(at)) <= new Date();
    // As the API answers an item: with the state of its expiry, 30 days being near (ADR-016 §9).
    const secretBody = (s: Secret) => {
      const left = s.expires_at === null ? null : new Date(s.expires_at).getTime() - Date.now();
      const expiry = left === null ? "none" : left <= 0 ? "expired" : left < 30 * 24 * 60 * 60 * 1000 ? "expiring" : "valid";
      return { ...s, expiry };
    };
    const notAllowedToReplace = problem(403, "USE008", "この秘密を差し替える権限がありません。持ち主のグループのメンバーだけが差し替えられます。");
    const notAllowedToChange = problem(403, "USE009", "この秘密の項目を変える権限がありません。持ち主のグループの管理者だけが、使い方の変更・停止・再開・削除をできます。");
    // A change answers with the item after it; allowed tells who may make it.
    const changeSecret = (id: string, allowed: (s: Secret) => boolean, notAllowed: MockResponse, change: (s: Secret) => MockResponse | null): MockResponse => {
      const s = fx.secrets.items.find((x) => x.id === id);
      if (!s) return problem(404, "USE001", "指定された秘密の項目はありません。");
      if (!allowed(s)) return notAllowed;
      const draft = clone(s);
      const refused = change(draft);
      if (refused) return refused;
      Object.assign(s, draft);
      return ok(secretBody(s));
    };
    const byMembers = (s: Secret) => inGroup(s.group_id, "members");
    const byManagers = (s: Secret) => inGroup(s.group_id, "managers");
    const setSecretStatus = (id: string, status: "active" | "suspended") =>
      changeSecret(id, byManagers, notAllowedToChange, (s) => {
        if (s.status !== status) Object.assign(s, { status, updated_at: now() });
        return null;
      });
    const keepsAManager = (g: Group, managers: number[]): MockResponse | null => {
      if (managers.length === 0) return problem(409, "UGR009", "最後の管理者は外せません。先にほかの人を管理者にしてください。");
      if (g.managers.some(isActive) && !managers.some(isActive)) {
        return problem(409, "UGR010", "有効な管理者がいなくなるため外せません。先にほかの人を管理者にしてください。");
      }
      return null;
    };
    // The refusal of deactivating or deleting the only active manager (ADR-013, ADR-022) or owner
    // (ADR-026): one answer names all; groups and apps only when there are some.
    const unmanaged = (systemUsers: SystemUser[], userId: number, query: URLSearchParams): MockResponse | null => {
      const groups = fx.groups.items.filter((g) => g.managers.includes(userId) && !g.managers.some((m) => m !== userId && isActive(m)));
      const apps = fx.apps.items.filter((a) => a.owners.includes(userId) && !a.owners.some((o) => o !== userId && isActive(o)));
      if ((systemUsers.length === 0 && groups.length === 0 && apps.length === 0) || query.get("force") === "1") return null;
      return { status: 409, body: {
        detail: systemUsers.length > 0 ? "[UAU020] このユーザだけが管理するシステムユーザがあります。" 
          : groups.length > 0 ? "[UAU024] このユーザだけが管理するグループがあります。" : "[UAU025] このユーザだけが持ち主のアプリがあります。",
        system_users: systemUsers.map((s) => ({ id: s.id, app_id: s.app.id, name: s.name })),
        ...(groups.length > 0 ? { groups: groups.map((g) => ({ id: g.id, name: g.name })) } : {}),
        ...(apps.length > 0 ? { apps: apps.map((a) => ({ id: a.id, name: a.name })) } : {}),
      } };
    };
    // As the API: a live system user, then who may change it, then the change; a change answers with it.
    // As the API: the scopes the app may give its system users, which are its grants for system users in effect.
    const assignableScopes = (app: string) =>
      fx.grants.items
        .filter((g) => g.app.id === app && g.mode === "system_user" && grantBody(g).in_effect)
        .map((g) => {
          const api = fx.apis.items.find((x) => x.id === g.api_id)!;
          return { api: { id: api.id, name: api.name }, scope: g.scope, description: api.scopes.find((x) => x.name === g.scope)?.description ?? "" };
        });
    const systemUserBody = (s: SystemUser) => {
      const assignable = assignableScopes(s.app.id);
      return { ...s, scopes: s.scopes.map((x) => ({ ...x, in_effect: assignable.some((a) => a.api.id === x.api.id && a.scope === x.scope) })) };
    };
    const changeSystemUser = (id: string, notAllowed: string, change: (s: SystemUser) => MockResponse | null): MockResponse => {
      const s = systemUser(id);
      if (!s || s.deleted_at) return problem(404, "USY001", "指定されたシステムユーザーはありません。");
      if (this.role !== "admin" && !s.managers.includes(Number(this.claims().id))) {
        return problem(403, notAllowed, notAllowed === "USY007" ? "このシステムユーザーを消す権限がありません。" : "このシステムユーザーを変える権限がありません。");
      }
      const draft = clone(s);
      const refused = change(draft);
      if (refused) return refused;
      Object.assign(s, draft);
      return ok(systemUserBody(s));
    };
    const nameTaken = (app: string, name: string) => liveSystemUsers().some((x) => x.app.id === app && x.name === name);
    const duplicateName = problem(409, "USY005", "アプリに同じ名前のシステムユーザーがあります。");
    const systemUserNameErrors = (name: unknown, required: boolean): InputError[] => {
      if (name === undefined || name === null) return required ? [{ field: "name", code: "missing", message: "入力してください。" }] : [];
      const n = [...String(name)].length;
      if (n < 1) return [{ field: "name", code: "too_short", message: "入力してください。" }];
      if (n > 64) return [{ field: "name", code: "too_long", message: "64 文字までにしてください。" }];
      return [];
    };

    return [
      // ---- authentication ----
      ["GET", /^\/api\/auth\/sign-in$/, () => this.signedIn() ?? ok(this.claims())],
      ["POST", /^\/api\/auth\/sign-in$/, ({ body }) => {
        if (!body.email || !body.password) return { status: 400, body: { detail: "[UAU007] メールアドレスもしくはパスワードが間違っています。" } };
        this.role = body.email === fx.signInAdmin.email ? "admin" : "user";
        return ok(null, 201);
      }],
      ["DELETE", /^\/api\/auth\/sign-in$/, () => {
        this.role = "anonymous";
        return noContent;
      }],
      ["POST", /^\/api\/auth\/sign-up$/, ({ body }) => {
        const bad = invalid(String(body.password ?? "").length < 8 ? [tooShort("password", 8)] : []);
        if (bad) return bad;
        this.role = "unverified";
        return ok({ user_id: ++this.nextId, email: body.email, validated: false }, 201);
      }],
      ["POST", /^\/api\/auth\/refresh$/, () => this.signedIn() ?? ok(null, 201)],
      ["POST", /^\/api\/auth\/validate-code$/, () => this.signedIn() ?? ok(null, 201)],
      ["POST", /^\/api\/auth\/validate-email$/, ({ body }) => {
        if (body.code !== "123456") return { status: 400, body: { detail: "[UAU004] 検証用コードの検証に失敗しました。" } };
        this.role = "uninitialized";
        return ok(null, 201);
      }],
      ["GET", /^\/api\/auth\/validate-code$/, () => ok(null)],
      ["POST", /^\/api\/auth\/reset-password-send-url$/, () => ok(null, 201)],
      ["POST", /^\/api\/auth\/reset-password$/, () => ok(null, 201)],
      ["PATCH", /^\/api\/auth\/password$/, auth(() => noContent)],
      ["POST", /^\/api\/auth\/users$/, auth(({ body }) => {
        const bad = userInfoErrors(body);
        if (bad) return bad;
        const id = ++this.nextId;
        fx.users.push({ id, email: String(body.email), employee_num: String(body.employee_num), last_name: String(body.last_name),
          first_name: String(body.first_name), name: `${body.last_name} ${body.first_name}`, phs_number: (body.phs_number as string) ?? null,
          is_admin: false, organization_id: null as unknown as number, organization_name: null as unknown as string, status: "active" });
        return ok({ user_id: id, email: body.email, validated: false }, 201);
      })],

      // ---- users ----
      ["GET", /^\/api\/users$/, ({ query }) => {
        const listed = fx.users.filter((u) => u.status === (query.get("status") ?? "active"));
        return ok(query.get("only_before_assign") ? listed.filter((u) => !u.organization_id) : listed);
      }],
      ["GET", /^\/api\/users\/(\d+)$/, ({ params: [id] }) => {
        // As in the server, the list above leaves out the startup admin.
        const u = [{ ...fx.signInAdmin, status: "active" }, ...fx.users].find((x) => String(x.id) === id);
        return u ? ok(u) : notFound("[UAU013] 指定されたユーザは存在しません。");
      }],
      ["POST", /^\/api\/users$/, auth(({ body }) => {
        const bad = userInfoErrors(body);
        if (bad) return bad;
        this.role = "user";
        return ok({ ...this.claims(), ...body }, 201);
      })],
      ["PATCH", /^\/api\/users$/, auth(({ body }) => userInfoErrors(body) ?? ok({ ...this.claims(), ...body }))],
      ["PATCH", /^\/api\/users\/(\d+)\/admin\/([01])$/, auth(({ params: [id, flag] }) => {
        const u = fx.users.find((x) => String(x.id) === id);
        if (!u) return notFound("[UAU013] 指定されたユーザは存在しません。");
        u.is_admin = flag === "1";
        return ok(u);
      })],
      ["PATCH", /^\/api\/users\/(\d+)\/active\/([01])$/, auth(({ params: [id, flag], query }) => {
        if (this.role !== "admin") return { status: 403, body: { detail: "[UAU107] ユーザの無効化・有効化の権限がありません。" } };
        if (id === String(fx.signInAdmin.id)) return { status: 400, body: { detail: "[UAU018] 自身を無効化・有効化することはできません。" } };
        const u = fx.users.find((x) => String(x.id) === id);
        if (!u) return notFound("[UAU013] 指定されたユーザは存在しません。");
        if (flag === "0" && u.status === "active") {
          // ADR-013, ADR-022: running system users, groups and apps with no one else active are named,
          // or, with force=1, the system users are stopped and the rest stay.
          const alone = liveSystemUsers().filter((s) => s.is_active && managers(s).includes(u.id) &&
            !managers(s).some((m) => m !== u.id && isActive(m)));
          const refused = unmanaged(alone, u.id, query);
          if (refused) return refused;
          alone.forEach((s) => setActive(s, false));
        }
        u.status = flag === "1" ? "active" : "deactivated";
        return ok(u);
      })],

      ["DELETE", /^\/api\/users\/(\d+)$/, auth(({ params: [id], query }) => {
        if (this.role !== "admin") return { status: 403, body: { detail: "[UAU108] ユーザの削除権限がありません。" } };
        if (id === String(fx.signInAdmin.id)) return { status: 400, body: { detail: "[UAU021] 自身を削除することはできません。" } };
        const u = fx.users.find((x) => String(x.id) === id);
        if (!u) return notFound("[UAU013] 指定されたユーザは存在しません。");
        if (u.status === "deleted") return ok(u);
        // ADR-013: unlike deactivating, stopped system users count too; force=1 deletes them.
        const alone = liveSystemUsers().filter((s) => managers(s).includes(u.id) &&
          !managers(s).some((m) => m !== u.id && isActive(m)));
        const refused = unmanaged(alone, u.id, query);
        if (refused) return refused;
        // The user leaves every group and app, even as its last manager or owner.
        for (const g of fx.groups.items) {
          g.members = g.members.filter((m) => m !== u.id);
          g.managers = g.managers.filter((m) => m !== u.id);
        }
        for (const a of fx.apps.items) a.owners = a.owners.filter((o) => o !== u.id);
        for (const s of alone) Object.assign(s, { deleted_at: now(), is_active: false });
        for (const s of liveSystemUsers()) {
          if (managers(s).includes(u.id)) s.managers = managers(s).filter((m) => m !== u.id);
        }
        Object.assign(u, { status: "deleted", is_admin: false });
        return ok(u);
      })],

      // ---- organizations ----
      ["GET", /^\/api\/organizations$/, () => ok(fx.organizations)],
      ["GET", /^\/api\/organizations\/(\d+)$/, ({ params: [id] }) => {
        const o = fx.organizations.find((x) => String(x.id) === id);
        if (!o) return notFound("[UOR002] 組織が見つかりません。");
        return ok({ ...o, users: fx.users.filter((u) => String(u.organization_id) === id) });
      }],
      ["GET", /^\/api\/organizations\/(\d+)\/parents$/, ({ params: [id] }) => {
        const path = [];
        for (let o = fx.organizations.find((x) => String(x.id) === id); o; o = fx.organizations.find((x) => x.id === o!.parent)) path.unshift(o);
        return ok(path);
      }],
      ["GET", /^\/api\/organizations\/(\d+)\/members$/, ({ params: [id] }) => ok(fx.users.filter((u) => String(u.organization_id) === id))],
      ["POST", /^\/api\/organizations$/, auth(({ body }) => {
        const o = { id: ++this.nextId, name: String(body.name), parent: (body.parent as number) ?? null };
        fx.organizations.push(o as (typeof fx.organizations)[number]);
        return ok(o, 201);
      })],
      ["DELETE", /^\/api\/organizations\/(\d+)$/, auth(({ params: [id] }) => {
        fx.organizations = fx.organizations.filter((o) => String(o.id) !== id);
        return noContent;
      })],
      ["POST", /^\/api\/organizations\/(\d+)\/members$/, auth(({ params: [id], body }) => {
        const u = fx.users.find((x) => x.id === Number(body.user_id));
        const o = fx.organizations.find((x) => String(x.id) === id);
        if (!u || !o) return notFound();
        Object.assign(u, { organization_id: o.id, organization_name: o.name });
        return ok(u, 201);
      })],
      ["DELETE", /^\/api\/organizations\/(\d+)\/members\/(\d+)$/, auth(({ params: [, userId] }) => {
        const u = fx.users.find((x) => String(x.id) === userId);
        if (u) Object.assign(u, { organization_id: null, organization_name: null });
        return noContent;
      })],

      // ---- sites ----
      ["GET", /^\/api\/sites$/, auth(() => ok(fx.sites))],
      ["POST", /^\/api\/sites$/, auth(({ body }) => {
        const s = { id: ++this.nextId, url: String(body.url) };
        fx.sites.push(s);
        return ok(s, 201);
      })],
      ["DELETE", /^\/api\/sites\/(\d+)$/, auth(({ params: [id] }) => {
        fx.sites = fx.sites.filter((s) => String(s.id) !== id);
        return noContent;
      })],
      ["GET", /^\/api\/ogp$/, auth(({ query }) => ok({ open_graph: {
        title: "サイトのタイトル", description: "サイトの説明", image: null, site_name: new URL(query.get("url") ?? "http://x").host,
      } }))],

      // ---- refresh sessions ----
      ["GET", /^\/api\/tokens\/my$/, auth(() => ok(fx.tokensMy))],
      ["GET", /^\/api\/tokens$/, auth(() => ok(fx.tokensAll))],
      ["POST", /^\/api\/tokens$/, auth(() => ok({ access_token: "mock-access-token", refresh_token: "mock-refresh-token" }))],
      ["DELETE", /^\/api\/tokens\/my\/key\/([^/]+)$/, auth(({ params: [key] }) => {
        fx.tokensMy = fx.tokensMy.filter((t) => t.key !== key);
        return noContent;
      })],

      // ---- audit log (admins only) ----
      // The cursor is the ID to page below, like the server's (which also encodes it).
      ["GET", /^\/api\/v3\/audit-events$/, auth(({ query }) => {
        if (this.role !== "admin") return problem(403, "UAL001", "監査ログの閲覧が許可されていません。");
        const before = Number(query.get("cursor") ?? 0);
        const matched = this.auditEvents(query).filter((e) => !before || e.id < before);
        const items = matched.slice(0, mockAuditPageSize);
        const next = matched.length > mockAuditPageSize ? String(items[items.length - 1].id) : null;
        return ok({ items, next_cursor: next });
      })],
      ["GET", /^\/api\/v3\/audit-events\/export$/, auth(({ query }) => {
        if (this.role !== "admin") return problem(403, "UAL002", "監査ログの書き出しが許可されていません。");
        const rows = this.auditEvents(query).map((e) => [e.id, e.occurred_at, e.actor_type, e.action, e.result].join(","));
        return { status: 200, text: ["id,occurred_at,actor_type,action,result", ...rows].join("\n"),
          headers: { "Content-Type": "text/csv; charset=utf-8", "Content-Disposition": 'attachment; filename="audit-events-mock.csv"' } };
      })],

      // ---- APIs (ADR-025, ADR-026): anyone signed in reads them ----
      ["GET", /^\/api\/v3\/apis$/, auth(() => ok({ items: fx.apis.items.map(apiAnswer) }))],
      ["POST", /^\/api\/v3\/apis$/, auth(({ body }) => {
        const bad = apiInputErrors({ name: "", ...body });
        if (bad) return bad;
        const a = fx.apps.items.find((x) => x.id === body.app_id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        if (!ownsApp(a)) return problem(403, "UAP002", "このアプリに API を作る権限がありません。");
        if (fx.apis.items.some((x) => x.app_id === a.id)) return problem(409, "UAP008", "このアプリには、もう API があります。");
        const id = `api-mock${++this.nextId}`;
        const api: Api = { id, app_id: a.id, identifier: `https://auth.example.com/apis/${id}`, name: String(body.name),
          description: String(body.description ?? ""), scopes: scopesOf(body), built_in: false, version: 1, created_at: now(), updated_at: now() };
        fx.apis.items.push(api);
        return { ...ok(apiAnswer(api), 201), headers: { Location: `/api/v3/apis/${id}` } };
      })],
      ["PATCH", /^\/api\/v3\/apis\/([^/]+)$/, auth(({ params: [id], body }) => {
        const bad = apiInputErrors(body);
        if (bad) return bad;
        const api = fx.apis.items.find((x) => x.id === id);
        if (!api) return problem(404, "UAP001", "指定された API はありません。");
        const a = fx.apps.items.find((x) => x.id === api.app_id);
        if (!a || !ownsApp(a)) return problem(403, "UAP004", "この API を変える権限がありません。");
        if (Number(body.version) !== api.version) return problem(409, "UAP005", "API がほかの操作で先に変わりました。読み直してから変えてください。");
        const kept = body.scopes ? scopesOf(body).map((x) => x.name) : api.scopes.map((x) => x.name);
        if (fx.grants.items.some((g) => g.api_id === id && !kept.includes(g.scope))) {
          return problem(409, "UAP009", "許可か申し込みのあるスコープは消せません。先に取り消してください。");
        }
        Object.assign(api, {
          name: String(body.name ?? api.name),
          description: String(body.description ?? api.description),
          scopes: body.scopes ? scopesOf(body) : api.scopes,
          version: api.version + 1,
          updated_at: now(),
        });
        return ok(apiAnswer(api));
      })],
      ["PUT", /^\/api\/v3\/apis\/([^/]+)\/token-grant-receiver$/, tokenGrants(({ params: [id], body }) => {
        const types = (body.authorization_details_types ?? []) as string[];
        const bad = inputProblem([
          ...(types.length === 0 ? [{ field: "authorization_details_types", code: "too_short", message: "1 つ以上入れてください。" }] : []),
          ...types.flatMap((t, i) => /^[a-z][a-z0-9_.:-]*$/.test(t) ? [] : [{ field: `authorization_details_types.${i}`, code: "invalid_format",
            message: "英小文字で始め、英小文字・数字・_ . - : だけにしてください。" }]),
        ]);
        if (bad) return bad;
        const api: Api | undefined = fx.apis.items.find((x) => x.id === id);
        if (!api) return problem(404, "UAP001", "指定された API はありません。");
        if (this.role !== "admin") return problem(403, "UAP010", "一時トークンの受け手を承認したり、外したりする権限がありません。");
        api.token_grant_receiver = { authorization_details_types: types, approved_by: Number(this.claims().id), approved_at: now() };
        return ok(apiAnswer(api));
      })],
      ["DELETE", /^\/api\/v3\/apis\/([^/]+)\/token-grant-receiver$/, tokenGrants(({ params: [id] }) => {
        const api: Api | undefined = fx.apis.items.find((x) => x.id === id);
        if (!api) return problem(404, "UAP001", "指定された API はありません。");
        if (this.role !== "admin") return problem(403, "UAP010", "一時トークンの受け手を承認したり、外したりする権限がありません。");
        api.token_grant_receiver = null;
        return noContent;
      })],

      // ---- apps (ADR-026): owners and admins see an app ----
      ["GET", /^\/api\/v3\/apps$/, auth(() => ok({ items: fx.apps.items.filter(ownsApp) }))],
      ["GET", /^\/api\/v3\/apps\/([^/]+)$/, auth(({ params: [id] }) => {
        const a = fx.apps.items.find((x) => x.id === id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        return ownsApp(a) ? ok(a) : problem(403, "UCA002", "このアプリを見る権限がありません。");
      })],
      ["POST", /^\/api\/v3\/apps$/, auth(({ body }) => {
        const bad = appInputErrors({ name: "", ...body });
        if (bad) return bad;
        const a = { id: `app-mock${++this.nextId}`, name: String(body.name), description: String(body.description ?? ""), url: appUrlOf(body.url),
          owners: [Number(this.claims().id)], approval: null, approval_request: null, stopped: null, version: 1, created_at: now(), updated_at: now() };
        fx.apps.items.push(a);
        return { ...ok(a, 201), headers: { Location: `/api/v3/apps/${a.id}` } };
      })],
      ["PATCH", /^\/api\/v3\/apps\/([^/]+)$/, auth(({ params: [id], body }) =>
        appInputErrors(body) ??
        changeApp(id, (draft) => {
          if (Number(body.version) !== draft.version) return problem(409, "UCA004", "アプリがほかの操作で先に変わりました。読み直してから変えてください。");
          draft.name = String(body.name ?? draft.name);
          draft.description = String(body.description ?? draft.description);
          const url = appUrlOf(body.url ?? draft.url);
          if (url !== draft.url && !draft.approval_request?.rejected_at) draft.approval_request = null;
          draft.url = url;
          return null;
        }))],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/owners$/, auth(({ params: [id], body }) =>
        changeApp(id, (draft) => {
          const account = Number(body.account_id);
          if (!isActive(account)) return problem(404, "UCA005", "足すユーザーがいないか、無効です。");
          if (!draft.owners.includes(account)) draft.owners = [...draft.owners, account].sort((x, y) => x - y);
          return null;
        }))],
      ["DELETE", /^\/api\/v3\/apps\/([^/]+)\/owners\/(\d+)$/, auth(({ params: [id, accountId] }) =>
        changeApp(id, (draft) => {
          const account = Number(accountId);
          if (!draft.owners.includes(account)) return problem(404, "UCA006", "指定されたユーザーは、アプリの持ち主ではありません。");
          const owners = draft.owners.filter((o) => o !== account);
          if (owners.length === 0) return problem(409, "UCA007", "最後の持ち主は外せません。先にほかの人を持ち主にしてください。");
          if (draft.owners.some(isActive) && !owners.some(isActive)) {
            return problem(409, "UCA008", "有効な持ち主がいなくなるため外せません。先にほかの人を持ち主にしてください。");
          }
          draft.owners = owners;
          return null;
        }))],

      // ---- SSO settings (ADR-010 §1.1): OIDC_ENABLED alone serves them ----
      ["GET", /^\/api\/v3\/apps\/([^/]+)\/sso$/, oidc(({ params: [id] }) => ssoOf(id, false, (s) => ok(s)))],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/sso$/, oidc(({ params: [id], body }) => {
        const bad = ssoInputErrors(body, true);
        if (bad) return bad;
        const a = fx.apps.items.find((x) => x.id === id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        if (!ownsApp(a)) return problem(403, "UCS002", "このアプリの SSO の設定を変える権限がありません。");
        if (this.sso[id]) return problem(409, "UCS004", "このアプリには、もう SSO の設定があります。");
        const uris = [...(body.redirect_uris as string[]), ...((body.post_logout_redirect_uris ?? []) as string[])];
        if (body.client_type === "public" && uris.some((u) => u.startsWith("http:"))) return problem(400, "UCS005", "public のアプリの戻り先は https にしてください。");
        const s: TMockSSO = {
          client_id: id, client_type: String(body.client_type), redirect_uris: body.redirect_uris as string[],
          post_logout_redirect_uris: (body.post_logout_redirect_uris ?? []) as string[], client_secrets: [], version: 1, created_at: now(), updated_at: now(),
        };
        this.sso[id] = s;
        return { ...ok(s, 201), headers: { Location: `/api/v3/apps/${id}/sso` } };
      })],
      ["PATCH", /^\/api\/v3\/apps\/([^/]+)\/sso$/, oidc(({ params: [id], body }) =>
        ssoInputErrors(body, false) ??
        ssoOf(id, true, (s) => {
          if (Number(body.version) !== s.version) return problem(409, "UCS003", "SSO の設定がほかの操作で先に変わりました。読み直してから変えてください。");
          const next = {
            client_type: String(body.client_type ?? s.client_type),
            redirect_uris: (body.redirect_uris ?? s.redirect_uris) as string[],
            post_logout_redirect_uris: (body.post_logout_redirect_uris ?? s.post_logout_redirect_uris) as string[],
          };
          if (next.client_type === "public" && [...next.redirect_uris, ...next.post_logout_redirect_uris].some((u) => u.startsWith("http:"))) {
            return problem(400, "UCS005", "public のアプリの戻り先は https にしてください。");
          }
          Object.assign(s, next, { version: s.version + 1, updated_at: now() });
          if (s.client_type === "public") s.client_secrets = [];
          return ok(s);
        }))],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/sso\/client-secrets$/, oidc(({ params: [id], body }) => {
        const errors: InputError[] = [];
        if (!String(body.name ?? "")) errors.push(required("name"));
        const days = Number(body.expires_in_days);
        if (!Number.isInteger(days) || days < 1 || days > 730) errors.push({ field: "expires_in_days", code: "out_of_range", message: "1〜730 にしてください。" });
        return inputProblem(errors) ?? ssoOf(id, true, (s) => {
          if (s.client_type === "public") return problem(409, "UCS007", "public のアプリは client_secret を持てません。");
          if (s.client_secrets.filter((c) => new Date(c.expires_at) > new Date()).length >= 5) {
            return problem(409, "UCS008", "期限の切れていない client_secret は 5 つまでです。使っていないものを消してから発行してください。");
          }
          const secret = {
            id: `cs-mock${++this.nextId}`, name: String(body.name), active: true, created_by: Number(this.claims().id),
            created_at: now(), expires_at: new Date(Date.now() + days * 86_400_000).toISOString().replace(/\.\d+Z$/, "Z"),
          };
          s.client_secrets.push(secret);
          return ok({ ...secret, value: `auth_cs_mock${this.nextId}secretvalue` }, 201);
        });
      })],
      ["PATCH", /^\/api\/v3\/apps\/([^/]+)\/sso\/client-secrets\/([^/]+)$/, oidc(({ params: [id, secretId], body }) =>
        ssoOf(id, true, (s) => {
          const c = s.client_secrets.find((x) => x.id === secretId);
          if (!c) return problem(404, "UCS006", "指定された client_secret はありません。");
          c.active = Boolean(body.active);
          return ok(c);
        }))],
      ["DELETE", /^\/api\/v3\/apps\/([^/]+)\/sso\/client-secrets\/([^/]+)$/, oidc(({ params: [id, secretId] }) =>
        ssoOf(id, true, (s) => {
          if (!s.client_secrets.some((x) => x.id === secretId)) return problem(404, "UCS006", "指定された client_secret はありません。");
          s.client_secrets = s.client_secrets.filter((x) => x.id !== secretId);
          return noContent;
        }))],

      // ---- the consent screen (ADR-026 §5) ----
      ["GET", /^\/api\/v3\/authorization-requests\/([^/]+)$/, auth(({ params: [id] }) =>
        this.openAuthorizationRequest(id, (r) => {
          const a = fx.apps.items.find((x) => x.id === r.app_id)!;
          return ok({ app: { id: a.id, name: a.name, approved: a.approval !== null, owners: a.owners }, scopes: r.scopes, apis: r.apis });
        }))],
      ["POST", /^\/api\/v3\/authorization-requests\/([^/]+)\/(allow|refuse)$/, auth(({ params: [id] }) =>
        this.openAuthorizationRequest(id, (r) => {
          r.open = false;
          return noContent;
        }))],

      // ---- the apps that can act for the person (ADR-026 §5) ----
      ["GET", /^\/api\/v3\/authorized-apps$/, oidc(() => ok({
        items: this.authorizedApps.map(({ app_id, ...rest }) => {
          const a = fx.apps.items.find((x) => x.id === app_id)!;
          return { app: { id: a.id, name: a.name, approved: a.approval !== null, stopped: a.stopped !== null }, ...rest };
        }),
      }))],
      ["DELETE", /^\/api\/v3\/authorized-apps\/([^/]+)$/, oidc(({ params: [id] }) => {
        const i = this.authorizedApps.findIndex((x) => x.app_id === id);
        if (i < 0) return problem(404, "UAZ002", "このアプリは、もうあなたの代わりに動けません。");
        this.authorizedApps.splice(i, 1);
        return noContent;
      })],

      // ---- the approval of apps (ADR-026 §8): owners request it, admins decide ----
      ["GET", /^\/api\/v3\/approval-requests$/, auth(() => {
        if (this.role !== "admin") return problem(403, "UAR007", "承認の申し込みの一覧を見る権限がありません。");
        const waits = (r: TAppApprovalRequest | null) => !!r && !r.rejected_at && new Date(r.expires_at) > new Date();
        return ok({ items: fx.apps.items.filter((a) => waits(a.approval_request)) });
      })],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/approval-requests$/, auth(({ params: [id], body }) => {
        const url = String(body.repository_url ?? "");
        if (!/^https?:\/\/[^/@]+(\/|$)/.test(url)) {
          return inputProblem([{ field: "repository_url", code: "invalid_format", message: "https:// か http:// で始まる URL にしてください。ユーザー名は付けません。" }])!;
        }
        const a = fx.apps.items.find((x) => x.id === id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        const me = Number(this.claims().id);
        if (!a.owners.includes(me)) return problem(403, "UAR006", "承認を申し込めるのは、アプリの持ち主だけです。");
        if (a.url && body.public_key) return problem(409, "UAR010", "URL のあるアプリでは、公開鍵を貼れません。認証アプリがアプリの URL から取ります。");
        if (!a.url && !isPublicJWK(String(body.public_key ?? ""))) {
          return inputProblem([{ field: "public_key", code: "invalid_format", message: "アプリが表示した公開鍵（JWK）を、そのまま貼ってください。秘密の鍵は貼れません。" }])!;
        }
        // Apps at .invalid publish no key.
        if (/\.invalid(\/|$)/.test(a.url)) {
          return problem(409, "UAR009", "アプリの URL の下の /auth-setup/jwks.json から、公開鍵を取れませんでした。アプリが動いていて鍵を作ってあるか、アプリの URL が合っているか確かめてください。");
        }
        a.approval_request = {
          id: `apr-mock${++this.nextId}`, key_thumbprint: "0ZcOCORZNYy-DWpqq30jZyJGHTN0d2HglBV3uiguA4I", app_url: a.url, repository_url: url,
          requested_by: me, requested_at: now(), expires_at: inAWeek(), rejected_by: null, rejected_at: null,
        };
        return ok(a);
      })],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/approval-requests\/([^/]+)\/approve$/, auth(({ params: [id, requestId] }) =>
        decide(id, requestId, (a, r, me) => {
          const { key_thumbprint, app_url, repository_url } = r;
          Object.assign(a, { approval: { approved_by: me, approved_at: now(), key_thumbprint, app_url, repository_url }, approval_request: null, updated_at: now() });
        }))],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/approval-requests\/([^/]+)\/reject$/, auth(({ params: [id, requestId] }) =>
        decide(id, requestId, (_, r, me) => {
          Object.assign(r, { rejected_by: me, rejected_at: now() });
        }))],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/(stop|resume)$/, auth(({ params: [id, action] }) => {
        if (this.role !== "admin") return problem(403, "UCA009", "アプリを止めたり、再開したりする権限がありません。");
        const a = fx.apps.items.find((x) => x.id === id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        a.stopped = action === "resume" ? null : a.stopped ?? { stopped_by: Number(this.claims().id), stopped_at: now() };
        return noContent;
      })],
      ["DELETE", /^\/api\/v3\/apps\/([^/]+)\/approval$/, auth(({ params: [id] }) => {
        const a = fx.apps.items.find((x) => x.id === id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        if (this.role !== "admin") return problem(403, "UAR002", "アプリを承認する権限がありません。");
        if (!a.approval) return problem(409, "UAR005", "このアプリは承認されていません。");
        Object.assign(a, { approval: null, updated_at: now() });
        return noContent;
      })],

      // ---- grants (ADR-026 §3): the app's owners ask, the API's owners decide ----
      ["GET", /^\/api\/v3\/apps\/([^/]+)\/grants$/, auth(({ params: [id] }) => {
        const a = fx.apps.items.find((x) => x.id === id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        if (!ownsApp(a)) return problem(403, "UAG003", "この許可の一覧を見る権限がありません。");
        return ok({ items: fx.grants.items.filter((g) => g.app.id === id).map(grantBody) });
      })],
      ["POST", /^\/api\/v3\/apps\/([^/]+)\/grants$/, auth(({ params: [id], body }) => {
        const modeError = ["delegated", "system_user"].includes(String(body.mode)) ? [] :
          [{ field: "mode", code: "invalid_format", message: "delegated か system_user にしてください。" }];
        const bad = inputProblem([...(body.api_id ? [] : [required("api_id")]), ...(body.scope ? [] : [required("scope")]), ...modeError]);
        if (bad) return bad;
        const a = fx.apps.items.find((x) => x.id === id);
        if (!a) return problem(404, "UCA001", "指定されたアプリはありません。");
        if (!ownsApp(a)) return problem(403, "UAG004", "このアプリで申し込む権限がありません。");
        const api = fx.apis.items.find((x) => x.id === body.api_id);
        if (!api) return problem(404, "UAP001", "指定された API はありません。");
        if (!api.scopes.some((x) => x.name === body.scope)) return problem(404, "UAG002", "API に、指定されたスコープはありません。");
        if (api.app_id === id) return problem(409, "UAG007", "アプリ自身の API には申し込めません。");
        const same = fx.grants.items.find((g) => g.app.id === id && g.api_id === api.id && g.scope === body.scope && g.mode === body.mode);
        // A scope whose grant policy lets the app have it is approved on request, by nobody.
        const policy = approvingPolicy(api, String(body.scope), a);
        const asked = { status: policy ? "approved" : "requested", requested_by: Number(this.claims().id), requested_at: now(),
          decided_by: null, decided_at: policy ? now() : null, approved_by_policy: policy };
        if (same) {
          // Asked again: a rejected one anew, one still requested if its policy now approves it.
          if (same.status === "rejected" || (same.status === "requested" && policy)) Object.assign(same, asked);
          return ok(grantBody(same));
        }
        const g: Grant = { id: `grant-mock${++this.nextId}`, app: { id: a.id, name: a.name }, api_id: api.id, scope: String(body.scope),
          mode: String(body.mode), ...asked };
        fx.grants.items.push(g);
        return ok(grantBody(g), 201);
      })],
      ["GET", /^\/api\/v3\/apis\/([^/]+)\/grants$/, auth(({ params: [id] }) => {
        const api = fx.apis.items.find((x) => x.id === id);
        if (!api) return problem(404, "UAP001", "指定された API はありません。");
        if (!decidesOn(api)) return problem(403, "UAG003", "この許可の一覧を見る権限がありません。");
        return ok({ items: fx.grants.items.filter((g) => g.api_id === id).map(grantBody) });
      })],
      ["POST", /^\/api\/v3\/grants\/([^/]+)\/approve$/, auth(({ params: [id] }) =>
        decideGrant(id, (g) => {
          // One approved because the app is approved becomes approved by someone.
          if (g.status !== "approved" || g.approved_by_policy === "on_request_by_approved_app") {
            Object.assign(g, { status: "approved", decided_by: Number(this.claims().id), decided_at: now(), approved_by_policy: null });
          }
          return null;
        }))],
      ["POST", /^\/api\/v3\/grants\/([^/]+)\/reject$/, auth(({ params: [id] }) =>
        decideGrant(id, (g) => {
          if (g.status === "approved") return problem(409, "UAG008", "許した申し込みは断れません。取り消してください。");
          if (g.status !== "rejected") Object.assign(g, { status: "rejected", decided_by: Number(this.claims().id), decided_at: now() });
          return null;
        }))],
      ["DELETE", /^\/api\/v3\/grants\/([^/]+)$/, auth(({ params: [id] }) => {
        const g = fx.grants.items.find((x) => x.id === id);
        if (!g) return problem(404, "UAG001", "指定された許可はありません。");
        const user = fx.apps.items.find((x) => x.id === g.app.id);
        const api = fx.apis.items.find((x) => x.id === g.api_id);
        if (!(user && ownsApp(user)) && !(api && decidesOn(api))) return problem(403, "UAG006", "この許可を取り消す権限がありません。");
        fx.grants.items = fx.grants.items.filter((x) => x.id !== id);
        return noContent;
      })],

      // ---- groups (ADR-022): members and admins see a group ----
      ["GET", /^\/api\/v3\/groups$/, secrets(() =>
        ok({ items: fx.groups.items.filter((g) => this.role === "admin" || g.members.includes(Number(this.claims().id))) }))],
      ["GET", /^\/api\/v3\/groups\/([^/]+)$/, secrets(({ params: [id] }) => {
        const g = fx.groups.items.find((x) => x.id === id);
        if (!g) return problem(404, "UGR001", "指定されたグループはありません。");
        if (this.role !== "admin" && !g.members.includes(Number(this.claims().id))) return problem(403, "UGR002", "このグループを見る権限がありません。");
        return ok(g);
      })],
      ["POST", /^\/api\/v3\/groups$/, secrets(({ body }) => {
        const bad = groupInputErrors(body);
        if (bad) return bad;
        const me = Number(this.claims().id);
        const g = { id: `group-mock${++this.nextId}`, name: String(body.name), description: String(body.description ?? ""),
          members: [me], managers: [me], system_users: [], version: 1, created_at: now(), updated_at: now() };
        fx.groups.items.push(g);
        return { ...ok(g, 201), headers: { Location: `/api/v3/groups/${g.id}` } };
      })],

      ["PATCH", /^\/api\/v3\/groups\/([^/]+)$/, secrets(({ params: [id], body }) => {
        const g = fx.groups.items.find((x) => x.id === id);
        const bad = groupInputErrors({ ...(g ?? {}), ...body });
        if (bad) return bad;
        return changeGroup(id, (draft) => {
          if (Number(body.version) !== draft.version) return problem(409, "UGR005", "グループがほかの操作で先に変わりました。読み直してから変えてください。");
          const name = String(body.name ?? draft.name);
          const description = String(body.description ?? draft.description);
          if (name === draft.name && description === draft.description) return null;
          Object.assign(draft, { name, description, version: draft.version + 1, updated_at: now() });
          return null;
        });
      })],
      ["DELETE", /^\/api\/v3\/groups\/([^/]+)$/, secrets(({ params: [id] }) => {
        const answer = changeGroup(id, () => null);
        if (answer.status === 403) return problem(403, "UGR004", "このグループを消す権限がありません。");
        if (answer.status !== 200) return answer;
        if (fx.secrets.items.some((x) => x.group_id === id || x.shares.some((y) => y.group_id === id))) {
          return problem(409, "UGR015", "秘密の項目か、ほかのグループから共有された項目が残っているグループは消せません。先に項目を削除し、共有を外してください。");
        }
        fx.groups.items = fx.groups.items.filter((x) => x.id !== id);
        return noContent;
      })],
      ["POST", /^\/api\/v3\/groups\/([^/]+)\/members$/, secrets(({ params: [id], body }) =>
        changeGroup(id, (g) => {
          const account = Number(body.account_id);
          if (!isActive(account)) return problem(404, "UGR006", "足すユーザーがいないか、無効です。");
          if (!g.members.includes(account)) g.members = [...g.members, account].sort((a, b) => a - b);
          return null;
        }))],
      ["DELETE", /^\/api\/v3\/groups\/([^/]+)\/members\/(\d+)$/, secrets(({ params: [id, accountId] }) =>
        changeGroup(id, (g) => {
          const account = Number(accountId);
          if (!g.members.includes(account)) return problem(404, "UGR007", "指定されたユーザーは、グループのメンバーではありません。");
          const managers = g.managers.filter((m) => m !== account);
          const refused = keepsAManager(g, managers);
          if (refused) return refused;
          g.members = g.members.filter((m) => m !== account);
          g.managers = managers;
          return null;
        }, Number(accountId)))],
      ["POST", /^\/api\/v3\/groups\/([^/]+)\/managers$/, secrets(({ params: [id], body }) =>
        changeGroup(id, (g) => {
          const account = Number(body.account_id);
          if (!isActive(account)) return problem(404, "UGR006", "足すユーザーがいないか、無効です。");
          if (!g.members.includes(account)) g.members = [...g.members, account].sort((a, b) => a - b);
          if (!g.managers.includes(account)) g.managers = [...g.managers, account].sort((a, b) => a - b);
          return null;
        }))],
      ["DELETE", /^\/api\/v3\/groups\/([^/]+)\/managers\/(\d+)$/, secrets(({ params: [id, accountId] }) =>
        changeGroup(id, (g) => {
          const account = Number(accountId);
          if (!g.managers.includes(account)) return problem(404, "UGR008", "指定されたユーザーは、グループの管理者ではありません。");
          const managers = g.managers.filter((m) => m !== account);
          const refused = keepsAManager(g, managers);
          if (refused) return refused;
          g.managers = managers;
          return null;
        }))],
      ["POST", /^\/api\/v3\/groups\/([^/]+)\/system-users$/, secrets(({ params: [id], body }) =>
        changeGroup(id, (g) => {
          const systemUserId = String(body.system_user_id ?? "");
          const s = systemUser(systemUserId);
          if (!s || s.deleted_at) return problem(404, "UGR012", "システムユーザーがいないか、削除されています。");
          if (this.role !== "admin" && !managers(s).includes(Number(this.claims().id))) {
            return problem(403, "UGR011", "システムユーザーの管理者でないため、グループに入れられません。");
          }
          if (g.system_users.includes(systemUserId)) return null;
          if (fx.groups.items.some((other) => other.system_users.includes(systemUserId))) {
            return problem(409, "UGR013", "このシステムユーザーは、ほかのグループに入っています。システムユーザーが入れるグループは 1 つだけです。");
          }
          g.system_users = [...g.system_users, systemUserId].sort();
          return null;
        }))],
      ["DELETE", /^\/api\/v3\/groups\/([^/]+)\/system-users\/([^/]+)$/, secrets(({ params: [id, systemUserId] }) => {
        const s = systemUser(systemUserId);
        const managesIt = !!s && managers(s).includes(Number(this.claims().id));
        return changeGroup(id, (g) => {
          if (!g.system_users.includes(systemUserId)) return problem(404, "UGR014", "このシステムユーザーは、グループに入っていません。");
          g.system_users = g.system_users.filter((x) => x !== systemUserId);
          return null;
        }, managesIt ? "anyone" : undefined);
      })],

      // ---- secret items (ADR-016): no answer carries a secret ----
      ["GET", /^\/api\/v3\/secret-kinds$/, secrets(() => ok(fx.secretKinds))],
      ["GET", /^\/api\/v3\/secrets$/, secrets(({ query }) => {
        const groupId = query.get("group_id") ?? "";
        const usableIn = (s: Secret, g: string) => s.group_id === g || s.shares.some((x) => x.group_id === g);
        return ok({ items: fx.secrets.items.filter((s) => (groupId ? usableIn(s, groupId) && inGroup(groupId, "members") : readsSecret(s))).map(secretBody) });
      })],
      ["GET", /^\/api\/v3\/secrets\/([^/]+)$/, secrets(({ params: [id] }) => {
        const s = fx.secrets.items.find((x) => x.id === id);
        if (!s) return problem(404, "USE001", "指定された秘密の項目はありません。");
        if (!readsSecret(s)) return problem(403, "USE002", "この秘密の項目を見る権限がありません。");
        return ok(secretBody(s));
      })],
      ["POST", /^\/api\/v3\/secrets$/, secrets(({ body }) => {
        const bad = secretInputErrors(body);
        if (bad) return bad;
        const groupId = String(body.group_id ?? "");
        if (!fx.groups.items.some((g) => g.id === groupId)) return problem(404, "USE003", "指定されたグループはありません。");
        if (!inGroup(groupId, "members")) {
          return problem(403, "USE004", "このグループに秘密の項目を登録する権限がありません。グループのメンバーだけが登録できます。");
        }
        if (fx.secrets.items.some((s) => s.group_id === groupId && s.name === body.name)) {
          return problem(409, "USE005", "グループに同じ名前の秘密の項目があります。");
        }
        if (expired(body.expires_at)) return problem(422, "USE006", "期限の過ぎた秘密は預けられません。");
        const s: Secret = { id: `secret-mock${++this.nextId}`, group_id: groupId, kind: String(body.kind), name: String(body.name),
          tags: (body.tags ?? []) as string[], usage: String(body.usage), attributes: keptAttributes(String(body.kind), (body.attributes ?? {}) as Record<string, string>),
          status: "active", version: 1, expires_at: (body.expires_at ?? null) as string | null, shares: [], created_at: now(), updated_at: now() };
        fx.secrets.items.push(s);
        return { ...ok(secretBody(s), 201), headers: { Location: `/api/v3/secrets/${s.id}` } };
      })],
      ["POST", /^\/api\/v3\/secrets\/([^/]+)\/versions$/, secrets(({ params: [id], body }) =>
        inputProblem(fieldsErrors("secrets", (body.secrets ?? {}) as Json, true)) ??
        changeSecret(id, byMembers, notAllowedToReplace, (s) => {
          const bad = inputProblem(kindSecretsErrors(s.kind, (body.secrets ?? {}) as Json));
          if (bad) return bad;
          if (expired(body.expires_at)) return problem(422, "USE006", "期限の過ぎた秘密は預けられません。");
          Object.assign(s, { version: s.version + 1, expires_at: body.expires_at ?? null, updated_at: now() });
          return null;
        }))],
      ["POST", /^\/api\/v3\/secrets\/([^/]+)\/rotate$/, secrets(({ params: [id] }) =>
        changeSecret(id, byMembers, notAllowedToReplace, (s) => {
          if (!fx.secretKinds.items.find((k) => k.kind === s.kind)?.rotatable) {
            return problem(422, "USE019", "この種類の秘密は、認証アプリからは入れ替えられません。新しい値に差し替えてください。");
          }
          if (s.status !== "active") return problem(409, "USE020", "停止中の秘密の項目は入れ替えられません。再開してからやり直してください。");
          // No server answers under the reserved name .invalid (RFC 2606).
          if ((s.attributes as Record<string, string>).host?.endsWith(".invalid")) {
            return problem(409, "USE021", "秘密を入れ替えられませんでした。属性と今の秘密の値が正しいか、認証アプリから接続先につながるかを確かめて、もう一度入れ替えてください。途中で止まっていても、続きから入れ替えます。");
          }
          Object.assign(s, { version: s.version + 1, expires_at: null, updated_at: now() });
          return null;
        }))],
      ["PATCH", /^\/api\/v3\/secrets\/([^/]+)$/, secrets(({ params: [id], body }) =>
        inputProblem(usages.includes(String(body.usage)) ? [] : [notOneOf("usage")]) ??
        changeSecret(id, byManagers, notAllowedToChange, (s) => {
          if (s.usage !== body.usage) Object.assign(s, { usage: String(body.usage), updated_at: now() });
          return null;
        }))],
      ["POST", /^\/api\/v3\/secrets\/([^/]+)\/suspend$/, secrets(({ params: [id] }) => setSecretStatus(id, "suspended"))],
      ["POST", /^\/api\/v3\/secrets\/([^/]+)\/resume$/, secrets(({ params: [id] }) => setSecretStatus(id, "active"))],
      ["DELETE", /^\/api\/v3\/secrets\/([^/]+)$/, secrets(({ params: [id] }) => {
        const answer = changeSecret(id, byManagers, notAllowedToChange, () => null);
        if (answer.status !== 200) return answer;
        fx.secrets.items = fx.secrets.items.filter((x) => x.id !== id);
        return noContent;
      })],
      ["PUT", /^\/api\/v3\/secrets\/([^/]+)\/shares\/([^/]+)$/, secrets(({ params: [id, groupId], body }) =>
        changeSecret(id, byManagers, problem(403, "USE012", "この秘密の項目を共有する権限がありません。持ち主のグループの管理者だけが共有できます。"), (s) => {
          if (!fx.groups.items.some((g) => g.id === groupId)) return problem(404, "USE003", "指定されたグループはありません。");
          if (groupId === s.group_id) return problem(422, "USE010", "持ち主のグループには共有できません。");
          if (expired(body.expires_at)) return problem(422, "USE011", "期限の過ぎた共有はできません。");
          const expiresAt = (body.expires_at ?? null) as string | null;
          const share = s.shares.find((x) => x.group_id === groupId);
          if (share?.expires_at === expiresAt) return null;
          if (share) share.expires_at = expiresAt;
          else s.shares.push({ group_id: groupId, expires_at: expiresAt, created_at: now() });
          s.updated_at = now();
          return null;
        }))],
      ["DELETE", /^\/api\/v3\/secrets\/([^/]+)\/shares\/([^/]+)$/, secrets(({ params: [id, groupId] }) =>
        changeSecret(
          id,
          (s) => byManagers(s) || (s.shares.some((x) => x.group_id === groupId) && inGroup(groupId, "managers")),
          problem(403, "USE014", "この共有を外す権限がありません。持ち主のグループか、共有されたグループの管理者だけが外せます。"),
          (s) => {
            if (!s.shares.some((x) => x.group_id === groupId)) return problem(404, "USE013", "この秘密の項目は、指定されたグループに共有されていません。");
            s.shares = s.shares.filter((x) => x.group_id !== groupId);
            s.updated_at = now();
            return null;
          }
        ))],

      // ---- system users (ADR-026): an owner of an approved app creates them; managers change them ----
      ["GET", /^\/api\/v3\/system-users$/, auth(({ query }) => {
        const app = query.get("app_id");
        return ok({ items: liveSystemUsers().filter((s) => app === null || s.app.id === app).map(systemUserBody) });
      })],
      ["GET", /^\/api\/v3\/system-users\/([^/]+)$/, auth(({ params: [id] }) => {
        const s = systemUser(id);
        return s ? ok(systemUserBody(s)) : problem(404, "USY001", "指定されたシステムユーザーはありません。");
      })],
      ["GET", /^\/api\/v3\/system-users\/([^/]+)\/assignable-scopes$/, auth(({ params: [id] }) => {
        const s = systemUser(id);
        if (!s || s.deleted_at) return problem(404, "USY001", "指定されたシステムユーザーはありません。");
        return ok({ items: assignableScopes(s.app.id) });
      })],
      ["POST", /^\/api\/v3\/system-users$/, auth(({ body }) => {
        const bad = inputProblem([
          ...(String(body.app_id ?? "") === "" ? [{ field: "app_id", code: "missing", message: "入力してください。" }] : []),
          ...systemUserNameErrors(body.name, true),
        ]);
        if (bad) return bad;
        const app = fx.apps.items.find((x) => x.id === body.app_id);
        if (!app) return problem(404, "USY002", "指定されたアプリはありません。");
        const me = Number(this.claims().id);
        if (!app.owners.includes(me)) return problem(403, "USY003", "システムユーザーを作れるのは、アプリの持ち主だけです。");
        if (!app.approval) return problem(409, "USY004", "承認されていないアプリは、システムユーザーを持てません。先に管理者にアプリを承認してもらってください。");
        if (nameTaken(app.id, String(body.name))) return duplicateName;
        const created: SystemUser = { id: `sysuser-mock${++this.nextId}`, app: { id: app.id, name: app.name }, name: String(body.name), created_by: me, managers: [me],
          is_active: true, version: 1, created_at: now(), updated_at: now(), deleted_at: null, scopes: [] };
        fx.systemUsers.items.push(created);
        return { ...ok(systemUserBody(created), 201), headers: { Location: `/api/v3/system-users/${created.id}` } };
      })],
      ["PATCH", /^\/api\/v3\/system-users\/([^/]+)$/, auth(({ params: [id], body }) => {
        const bad = inputProblem([
          ...(body.version === undefined || body.version === null ? [{ field: "version", code: "missing", message: "入力してください。" }] : []),
          ...systemUserNameErrors(body.name, false),
        ]);
        if (bad) return bad;
        return changeSystemUser(id, "USY006", (s) => {
          if (Number(body.version) !== s.version) return problem(409, "USY008", "システムユーザーがほかの操作で先に変わりました。読み直してから変えてください。");
          const name = body.name === undefined || body.name === null ? s.name : String(body.name);
          if (name !== s.name && nameTaken(s.app.id, name)) return duplicateName;
          const active = typeof body.is_active === "boolean" ? body.is_active : s.is_active;
          let scopes = s.scopes;
          if (Array.isArray(body.scopes)) {
            const assignable = assignableScopes(s.app.id);
            // A scope already given stays even while it is not in effect; only a new one has to be.
            const asked = (body.scopes as { api_id: string; scope: string }[]).map((x) =>
              s.scopes.find((k) => k.api.id === x.api_id && k.scope === x.scope) ?? assignable.find((k) => k.api.id === x.api_id && k.scope === x.scope));
            if (asked.some((k) => !k)) return problem(409, "USY013", "アプリがシステムユーザーとして使えないスコープは、割り当てられません。");
            scopes = asked.map((k) => ({ api: k!.api, scope: k!.scope }));
          }
          if (name !== s.name || active !== s.is_active || JSON.stringify(scopes) !== JSON.stringify(s.scopes))
            Object.assign(s, { name, is_active: active, scopes, version: s.version + 1, updated_at: now() });
          return null;
        });
      })],
      ["DELETE", /^\/api\/v3\/system-users\/([^/]+)$/, auth(({ params: [id] }) => {
        const refused = changeSystemUser(id, "USY007", (s) => {
          Object.assign(s, { deleted_at: now(), is_active: false });
          return null;
        });
        return refused.status === 200 ? noContent : refused;
      })],
      ["POST", /^\/api\/v3\/system-users\/([^/]+)\/managers$/, auth(({ params: [id], body }) =>
        changeSystemUser(id, "USY006", (s) => {
          const account = Number(body.account_id);
          if (!isActive(account)) return problem(404, "USY009", "管理者に足すユーザーがいないか、無効です。");
          s.managers = [...new Set([...s.managers, account])].sort((x, y) => x - y);
          return null;
        }))],
      ["DELETE", /^\/api\/v3\/system-users\/([^/]+)\/managers\/(\d+)$/, auth(({ params: [id, account] }) =>
        changeSystemUser(id, "USY006", (s) => {
          if (!s.managers.includes(Number(account))) return problem(404, "USY010", "指定されたユーザーは、システムユーザーの管理者ではありません。");
          const rest = s.managers.filter((m) => m !== Number(account));
          if (rest.length === 0) return problem(409, "USY011", "最後の管理者は外せません。先にほかの人を管理者にしてください。");
          if (!rest.some(isActive)) return problem(409, "USY012", "有効な管理者がいなくなるため外せません。先にほかの人を管理者にしてください。");
          s.managers = rest;
          return null;
        }))],
    ];
  }
}
