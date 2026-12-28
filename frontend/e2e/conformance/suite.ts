import { type APIRequestContext, type APIResponse, expect } from "@playwright/test";

export type Module = { testModule: string; variant?: Record<string, string> };
export type LogEntry = { result?: string; src: string; msg?: string; upload?: string; img?: string };
export type Visit = { url: string; method: string };

// The API of the conformance suite.
export class Suite {
  constructor(
    private readonly request: APIRequestContext,
    readonly url: string
  ) {}

  async waitUntilReady() {
    await expect
      .poll(() => this.request.get(`${this.url}/api/runner/available`).then((r) => r.status(), () => 0), { timeout: 120_000 })
      .toBe(200);
  }

  createPlan(name: string, config: object, variant?: Record<string, string>): Promise<{ id: string; modules: Module[] }> {
    const params = { planName: name, ...(variant && { variant: JSON.stringify(variant) }) };
    return json(this.request.post(`${this.url}/api/plan`, { params, data: config }));
  }

  async start(plan: string, module: Module): Promise<string> {
    const params = { test: module.testModule, plan, ...(module.variant && { variant: JSON.stringify(module.variant) }) };
    return (await json<{ id: string }>(this.request.post(`${this.url}/api/runner`, { params }))).id;
  }

  info(id: string): Promise<{ status: string; result: string }> {
    return json(this.request.get(`${this.url}/api/info/${id}`));
  }

  log(id: string): Promise<LogEntry[]> {
    return json(this.request.get(`${this.url}/api/log/${id}`));
  }

  // The URLs the test waits for the browser to open; none once it has ended.
  async takeVisits(id: string): Promise<Visit[]> {
    const response = await this.request.get(`${this.url}/api/runner/${id}`);
    if (!response.ok()) return [];
    const { browser } = (await response.json()) as { browser?: { urlsWithMethod: Visit[] } };
    const visits = browser?.urlsWithMethod ?? [];
    for (const { url } of visits) await this.request.post(`${this.url}/api/runner/browser/${id}/visit`, { params: { url } });
    return visits;
  }

  async uploadScreenshot(id: string, placeholder: string, png: Buffer) {
    await json(
      this.request.post(`${this.url}/api/log/${id}/images/${placeholder}`, {
        headers: { "Content-Type": "text/plain" },
        data: `data:image/png;base64,${png.toString("base64")}`,
      })
    );
  }
}

async function json<T>(sent: Promise<APIResponse>): Promise<T> {
  const response = await sent;
  if (!response.ok()) throw new Error(`${response.url()}: ${response.status()} ${await response.text()}`);
  return (await response.json()) as T;
}
