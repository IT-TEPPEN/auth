from flask import Flask
from sessions import session_store
from teppen_flask_auth import add_sign_in, get_signed_in_user, require_sign_in

server = Flask(__name__)
add_sign_in(server, session_store)
server.before_request(require_sign_in)


@server.get("/")
def top():
    return f"""<p id="user">{get_signed_in_user().id}</p>
<form method="post" action="/auth/sign-out"><button>サインアウト</button></form>"""


@server.route("/orders", methods=["GET", "POST"])
def orders():
    return {"user_id": get_signed_in_user().id}
