import os
from typing import Union

import requests
from apis import STOCK
from callers import show
from dash import Dash, Input, Output, html
from flask import request
from keys import key_store
from sessions import session_store
from teppen_flask_auth import ApiAuth, Person, SystemUser, add_auth_setup, authorize
from teppen_flask_auth.dash import add_sign_in_to_dash

app = Dash(__name__)
server = app.server
add_sign_in_to_dash(app, session_store, [STOCK])
add_auth_setup(server, key_store)


app.layout = [
    html.P(id="user"),
    html.Button("注文する", id="order"),
    html.P(id="ordered"),
    html.Form(html.Button("サインアウト"), action="/auth/sign-out", method="post"),
]


@app.callback(Output("user", "children"), Input("user", "id"))
@authorize(Person)
def show_user(who: Person, _):
    return who.profile and who.profile.name


@app.callback(Output("ordered", "children"), Input("order", "n_clicks"), prevent_initial_call=True)
@authorize(Person)
def order(who: Person, clicks):
    return f"{who.id} が {clicks} 回注文した"


@server.route("/orders", methods=["GET", "POST"])
@authorize(Person)
def orders(who: Person):
    return {"user_id": who.id}


@server.get("/stock-token")
@authorize(Person)
def stock_token(who: Person):
    return {"token": who.token_for(STOCK)}


@server.get("/api/orders")
@authorize(Person, SystemUser, scopes=["orders:read"])
def read_orders(who: Union[Person, SystemUser]):
    return show(who)


@server.post("/api/orders")
@authorize(Person, SystemUser, scopes=["orders:read", "orders:write"])
def add_order(who: Union[Person, SystemUser]):
    return show(who)


@server.get("/api/stock-token")
@authorize(Person, scopes=["orders:read"])
def stock_token_for_apps_too(who: Person):
    return {"token": who.token_for(STOCK)}


@server.get("/api/batch")
@authorize(SystemUser, scopes=["orders:read"])
def batch(who: SystemUser):
    return show(who)


@server.get("/api/batch-items")
@authorize(SystemUser, scopes=["orders:read"])
def batch_items(who: SystemUser):
    stock_api = ApiAuth(STOCK.identifier, request.args["system_user_id"])
    return requests.get(os.environ["STOCK_URL"], auth=stock_api, timeout=10).json()
