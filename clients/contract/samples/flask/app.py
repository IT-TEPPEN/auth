import os
from typing import Union

import requests
from apis import STOCK
from callers import show
from flask import Flask, request
from keys import key_store
from sessions import session_store
from teppen_flask_auth import ApiAuth, Person, SystemUser, add_auth_setup, add_sign_in, authorize, require_sign_in

server = Flask(__name__)
add_sign_in(server, session_store, [STOCK])
add_auth_setup(server, key_store)
server.before_request(require_sign_in)


@server.get("/")
@authorize(Person)
def top(who: Person):
    return f"""<p id="user">{who.id}</p>
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>"""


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
