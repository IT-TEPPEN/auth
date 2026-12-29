import { createSignIn, getApiToken, getCaller, getSignedInUser, requireScopes } from "@teppen/express-auth";
import express, { type RequestHandler } from "express";
import { sessionStore } from "../node/sessions.ts";

const stock = { identifier: process.env["STOCK_API"]!, scopes: ["items:read", "items:write"] };
const { routes, requireSignIn, requireApiToken } = createSignIn(sessionStore, [stock]);

const showUser: RequestHandler = (req, res) => {
  res.json({ user_id: getSignedInUser(req).id });
};
const showCaller: RequestHandler = (req, res) => {
  res.json(getCaller(req));
};

const app = express();
app.use(routes);
app.route("/orders").all(requireSignIn).get(showUser).post(showUser);
app.get("/stock-token", requireApiToken(stock), (req, res) => {
  res.json({ token: getApiToken(req, stock) });
});
app.get("/api/orders", requireScopes("orders:read"), showCaller);
app.post("/api/orders", requireScopes("orders:read", "orders:write"), showCaller);

app.listen(Number(process.env["PORT"]), "127.0.0.1");
