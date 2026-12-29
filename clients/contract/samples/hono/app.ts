import { serve } from "@hono/node-server";
import { createSignIn, requireScopes } from "@teppen/hono-auth";
import { Hono } from "hono";
import { sessionStore } from "../node/sessions.ts";

const { routes, requireSignIn } = createSignIn(sessionStore);

const app = new Hono();
app.route("/", routes);
app.on(["GET", "POST"], "/orders", requireSignIn, (c) => c.json({ user_id: c.var.signedInUser.id }));
app.get("/api/orders", requireScopes("orders:read"), (c) => c.json(c.var.caller));
app.post("/api/orders", requireScopes("orders:read", "orders:write"), (c) => c.json(c.var.caller));

serve({ fetch: app.fetch, hostname: "127.0.0.1", port: Number(process.env["PORT"]) });
