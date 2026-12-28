import { execFileSync } from "node:child_process";
import { generateKeyPairSync } from "node:crypto";
import { fileURLToPath } from "node:url";

import { type APIRequestContext, type Browser, type BrowserContext, expect, type Page, test } from "@playwright/test";

import { type Expected, expected } from "./expected";
import { type Module, Suite, type Visit } from "./suite";

const auth = "https://localhost:9443";
const suiteURL = "https://localhost:8443";
const alias = "auth";
const admin = { email: "admin@example.com", password: "admin-password" };

test.use({ ignoreHTTPSErrors: true });

test("OpenID conformance: Config OP and Basic OP", async ({ browser, request }) => {
  test.setTimeout(600_000);
  await post(request, "/api/auth/sign-in", admin);
  const [client, client2] = [await makeClient(request, "1"), await makeClient(request, "2")];
  allowWithoutPKCE([client.client_id, client2.client_id]);
  const suite = new Suite(request, suiteURL);
  await suite.waitUntilReady();

  const config = {
    alias,
    server: { discoveryUrl: `${auth}/.well-known/openid-configuration` },
    client,
    client_secret_post: client,
    client2,
  };
  const plans = [
    await suite.createPlan("oidcc-config-certification-test-plan", config),
    await suite.createPlan("oidcc-basic-certification-test-plan", config, {
      server_metadata: "discovery",
      client_registration: "static_client",
    }),
  ];
  for (const plan of plans) {
    expect(plan.modules.length).toBeGreaterThan(0);
    // One at a time: the tests of a plan share the redirect_uri.
    for (const module of plan.modules) {
      await test.step(module.testModule, () => runModule(browser, suite, plan.id, module));
    }
  }
});

async function runModule(browser: Browser, suite: Suite, plan: string, module: Module) {
  const name = module.testModule;
  const id = await suite.start(plan, module);
  const context = await browser.newContext({ ignoreHTTPSErrors: true });
  const person = new Person(context);
  const giveUp = Date.now() + 90_000;
  let info = await suite.info(id);
  while (!["FINISHED", "INTERRUPTED"].includes(info.status) && Date.now() < giveUp) {
    for (const visit of await suite.takeVisits(id)) await person.open(visit);
    for (const { upload, img } of await suite.log(id)) {
      if (upload && !img && person.lastScreen) await suite.uploadScreenshot(id, upload, person.lastScreen.png);
    }
    await new Promise((resolve) => setTimeout(resolve, 200));
    info = await suite.info(id);
  }
  await context.close();

  const log = await suite.log(id);
  await test.info().attach(`${name}.json`, { body: JSON.stringify(log, null, 2), contentType: "application/json" });
  if (info.result === "REVIEW" && person.lastScreen) {
    await test.info().attach(`${name}.png`, { body: person.lastScreen.png, contentType: "image/png" });
  }
  const found = (result: string) => log.filter((e) => e.result === result).map((e) => e.src);
  expect(info.status, name).toBe("FINISHED");
  const actual = { result: info.result, failures: found("FAILURE"), warnings: found("WARNING") };
  const want: Expected | undefined = expected[name];
  expect.soft(actual, name).toEqual({
    result: want?.result ?? "PASSED",
    failures: [],
    warnings: want?.result === "WARNING" ? want.warnings : [],
  });
  if (want?.result === "REVIEW") expect.soft(person.lastScreen?.kind, `${name}: the screen shown`).toBe(want.screen);
}

// Person is the one at the browser: signs in and allows the app whenever the auth app asks.
class Person {
  // The auth app's screen seen last at the latest visit, before anything was entered.
  lastScreen?: { kind: "sign-in" | "consent" | "error"; png: Buffer };

  constructor(private readonly context: BrowserContext) {}

  async open({ url, method }: Visit) {
    this.lastScreen = undefined;
    const page = await this.context.newPage();
    await (method === "POST" ? submitForm(page, url) : page.goto(url));

    const email = page.locator("#email");
    const allow = page.getByRole("button", { name: "許可する" });
    // The suite's page has sent the answer on to the suite.
    const answered = page.locator("#submission_complete");
    const error = page.locator("body", { hasText: /"error"/ });
    for (;;) {
      await answered.or(email).or(allow).or(error).first().waitFor({ state: "attached" });
      if (page.url().startsWith(suiteURL)) {
        await answered.waitFor({ state: "attached" });
        break;
      }
      const kind = (await email.count()) ? "sign-in" : (await allow.count()) ? "consent" : "error";
      this.lastScreen = { kind, png: await page.screenshot() };
      if (kind === "error") break;
      if (kind === "sign-in") {
        await email.fill(admin.email);
        await page.locator("#password").fill(admin.password);
      }
      const { pathname } = new URL(page.url());
      const left = page.waitForURL((to) => to.pathname !== pathname);
      await (kind === "sign-in" ? page.locator("button[type=submit]") : allow).click();
      await left;
    }
    await page.close();
  }
}

// submitForm sends the query of url as a form from another site.
async function submitForm(page: Page, url: string) {
  const { origin, pathname, searchParams } = new URL(url);
  const attribute = (value: string) => value.replaceAll("&", "&amp;").replaceAll('"', "&quot;");
  const fields = [...searchParams].map(([name, value]) => `<input type="hidden" name="${attribute(name)}" value="${attribute(value)}">`);
  await page.goto(`${suiteURL}/login.html`);
  await page.setContent(`<form method="post" action="${attribute(origin + pathname)}">${fields.join("")}<button>send</button></form>`);
  const left = page.waitForURL((to) => to.pathname !== "/login.html");
  await page.getByRole("button", { name: "send" }).click();
  await left;
}

async function post<T = void>(request: APIRequestContext, path: string, data: object = {}): Promise<T> {
  const response = await request.post(auth + path, { data });
  if (!response.ok()) throw new Error(`${path}: ${response.status()} ${await response.text()}`);
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

// makeClient makes an approved confidential app: only those are given offline_access.
async function makeClient(request: APIRequestContext, name: string) {
  const { id } = await post<{ id: string }>(request, "/api/v3/apps", { name: `conformance-${name}` });
  const { publicKey } = generateKeyPairSync("ec", { namedCurve: "P-256" });
  const requested = await post<{ approval_request: { id: string } }>(request, `/api/v3/apps/${id}/approval-requests`, {
    repository_url: "https://git.example/conformance",
    public_key: JSON.stringify(publicKey.export({ format: "jwk" })),
  });
  await post(request, `/api/v3/apps/${id}/approval-requests/${requested.approval_request.id}/approve`);
  await post(request, `/api/v3/apps/${id}/sso`, {
    client_type: "confidential",
    redirect_uris: [`${suiteURL}/test/a/${alias}/callback`],
  });
  const secret = await post<{ value: string }>(request, `/api/v3/apps/${id}/sso/client-secrets`, { name: "conformance", expires_in_days: 1 });
  return { client_id: id, client_secret: secret.value };
}

// allowWithoutPKCE starts the app again with the setting: most tests of Basic OP send no PKCE.
function allowWithoutPKCE(clientIDs: string[]) {
  const compose = fileURLToPath(new URL("./compose.yaml", import.meta.url));
  execFileSync("docker", ["compose", "-f", compose, "up", "-d", "--no-build", "--no-deps", "--wait", "app"], {
    env: { ...process.env, OIDC_PKCE_OPTIONAL_CLIENTS: clientIDs.join(",") },
    stdio: "inherit",
  });
}
