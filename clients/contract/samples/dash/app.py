from dash import Dash, Input, Output, html
from sessions import session_store
from teppen_flask_auth import get_signed_in_user
from teppen_flask_auth.dash import add_sign_in_to_dash

app = Dash(__name__)
server = app.server
add_sign_in_to_dash(app, session_store)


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
