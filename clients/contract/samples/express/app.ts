import { createAuth, Person, SystemUser } from "@teppen/express-auth";
import express from "express";
import { show } from "../node/callers.ts";
import { keyStore } from "../node/keys.ts";
import { sessionStore } from "../node/sessions.ts";

const stock = { identifier: process.env["STOCK_API"]!, scopes: ["items:read", "items:write"] };
const { routes, authorize, fetchAsSystemUser } = createAuth({ sessionStore, keyStore, otherApis: [stock] });
const read = { scopes: ["orders:read"] } as const;
const write = { scopes: ["orders:read", "orders:write"] } as const;

const showUser = authorize(Person)((who, _req, res) => res.json({ user_id: who.id }));

const app = express();
app.use(routes);
app.route("/orders").get(showUser).post(showUser);
app.get(
  "/stock-token",
  authorize(Person)(async (who, _req, res) => res.json({ token: await who.tokenFor(stock) })),
);
app.get("/api/orders", authorize(Person, SystemUser, read)((who, _req, res) => res.json(show(who))));
app.post("/api/orders", authorize(Person, SystemUser, write)((who, _req, res) => res.json(show(who))));
app.get(
  "/api/stock-token",
  authorize(Person, read)(async (who, _req, res) => res.json({ token: await who.tokenFor(stock) })),
);
app.get("/api/batch", authorize(SystemUser, read)((who, _req, res) => res.json(show(who))));
app.get(
  "/api/batch-items",
  authorize(SystemUser, read)(async (_who, req, res) => {
    const stockFetch = fetchAsSystemUser(stock.identifier, String(req.query["system_user_id"]));
    res.json(await (await stockFetch(process.env["STOCK_URL"]!)).json());
  }),
);

app.listen(Number(process.env["PORT"]), "127.0.0.1");
