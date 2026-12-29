import { createSignIn, getCaller, getSignedInUser, requireScopes } from "@teppen/express-auth";
import express, { type RequestHandler } from "express";
import { sessionStore } from "../node/sessions.ts";

const { routes, requireSignIn } = createSignIn(sessionStore);

const showUser: RequestHandler = (req, res) => {
  res.json({ user_id: getSignedInUser(req).id });
};
const showCaller: RequestHandler = (req, res) => {
  res.json(getCaller(req));
};

const app = express();
app.use(routes);
app.route("/orders").all(requireSignIn).get(showUser).post(showUser);
app.get("/api/orders", requireScopes("orders:read"), showCaller);
app.post("/api/orders", requireScopes("orders:read", "orders:write"), showCaller);

app.listen(Number(process.env["PORT"]), "127.0.0.1");
