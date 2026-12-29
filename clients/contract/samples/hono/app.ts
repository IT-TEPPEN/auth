import { serve } from "@hono/node-server";
import { createAuth, Person, SystemUser } from "@teppen/hono-auth";
import { Hono } from "hono";
import { show } from "../node/callers.ts";
import { keyStore } from "../node/keys.ts";
import { sessionStore } from "../node/sessions.ts";

const stock = { identifier: process.env["STOCK_API"]!, scopes: ["items:read", "items:write"] };
const { routes, authorize, fetchAsSystemUser } = createAuth({ sessionStore, keyStore, otherApis: [stock] });
const read = { scopes: ["orders:read"] } as const;
const write = { scopes: ["orders:read", "orders:write"] } as const;

const app = new Hono();
app.route("/", routes);
app.on(["GET", "POST"], "/orders", authorize(Person), (c) => c.json({ user_id: c.var.who.id }));
app.get("/stock-token", authorize(Person), async (c) => c.json({ token: await c.var.who.tokenFor(stock) }));
app.get("/api/orders", authorize(Person, SystemUser, read), (c) => c.json(show(c.var.who)));
app.post("/api/orders", authorize(Person, SystemUser, write), (c) => c.json(show(c.var.who)));
app.get("/api/stock-token", authorize(Person, read), async (c) => c.json({ token: await c.var.who.tokenFor(stock) }));
app.get("/api/batch", authorize(SystemUser, read), (c) => c.json(show(c.var.who)));
app.get("/api/batch-items", authorize(SystemUser, read), async (c) => {
  const stockFetch = fetchAsSystemUser(stock.identifier, c.req.query("system_user_id"));
  return c.json(await (await stockFetch(process.env["STOCK_URL"]!)).json());
});

serve({ fetch: app.fetch, hostname: "127.0.0.1", port: Number(process.env["PORT"]) });
