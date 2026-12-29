from apis import STOCK, STOCK_FOR_CALLERS
from dash import Dash, Input, Output, html
from keys import key_store
from sessions import session_store
from teppen_flask_auth import (
    add_auth_setup,
    get_api_token,
    get_api_token_for_caller,
    get_caller,
    get_signed_in_user,
    require_scopes,
)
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
def show_user(_):
    return get_signed_in_user().name


@app.callback(Output("ordered", "children"), Input("order", "n_clicks"), prevent_initial_call=True)
def order(clicks):
    return f"{get_signed_in_user().id} が {clicks} 回注文した"


@server.route("/orders", methods=["GET", "POST"])
def orders():
    return {"user_id": get_signed_in_user().id}


@server.get("/stock-token")
def stock_token():
    return {"token": get_api_token(STOCK)}


@server.get("/api/orders")
@require_scopes("orders:read")
def read_orders():
    return show_caller()


@server.post("/api/orders")
@require_scopes("orders:read", "orders:write")
def add_order():
    return show_caller()


@server.get("/api/stock-token")
@require_scopes("orders:read")
def stock_token_for_caller():
    return {"token": get_api_token_for_caller(STOCK_FOR_CALLERS)}


def show_caller():
    caller = get_caller()
    return {**vars(caller), "scopes": list(caller.scopes)}
