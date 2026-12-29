from typing import Sequence

from dash import Dash
from flask import Flask, Response
from teppen_auth_core import OtherApi, SessionStore

from .sign_in import add_sign_in, require_sign_in

# The calls of the callbacks cannot show the sign-in themselves, so the page goes there.
_SCRIPT = """(() => {
  const call = window.fetch;
  window.fetch = async (...args) => {
    const res = await call(...args);
    if (res.status === 401 && new URL(res.url).pathname.includes("/_dash-")) {
      const { pathname, search, hash } = location;
      location.assign(`/auth/sign-in?return_to=${encodeURIComponent(pathname + search + hash)}`);
    }
    return res;
  };
})();
"""


def add_sign_in_to_dash(app: Dash, session_store: SessionStore, other_apis: Sequence[OtherApi] = ()) -> None:
    """Lets nobody see the app without signing in. Use get_signed_in_user in callbacks, not in a
    layout function: Dash also calls that when nobody has asked for the page."""
    server = app.server
    if not isinstance(server, Flask):
        raise Exception("Flask で動く Dash だけに対応しています。")
    add_sign_in(server, session_store, other_apis)
    server.before_request(require_sign_in)
    server.add_url_rule("/auth/dash.js", "teppen_auth_dash", lambda: Response(_SCRIPT, mimetype="text/javascript"))
    app.config.external_scripts.append("/auth/dash.js")
