from apis import STOCK, STOCK_FOR_CALLERS
from flask import Flask
from keys import key_store
from sessions import session_store
from teppen_flask_auth import (
    add_auth_setup,
    add_sign_in,
    get_api_token,
    get_api_token_for_caller,
    get_caller,
    get_signed_in_user,
    require_scopes,
    require_sign_in,
)

server = Flask(__name__)
add_sign_in(server, session_store, [STOCK])
add_auth_setup(server, key_store)
server.before_request(require_sign_in)


@server.get("/")
def top():
    return f"""<p id="user">{get_signed_in_user().id}</p>
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>"""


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
