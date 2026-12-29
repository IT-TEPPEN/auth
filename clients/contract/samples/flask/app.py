from apis import STOCK
from flask import Flask
from sessions import session_store
from teppen_flask_auth import add_sign_in, get_api_token, get_caller, get_signed_in_user, require_scopes, require_sign_in

server = Flask(__name__)
add_sign_in(server, session_store, [STOCK])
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


def show_caller():
    caller = get_caller()
    return {**vars(caller), "scopes": list(caller.scopes)}
