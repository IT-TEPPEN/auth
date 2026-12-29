from typing import Callable
from urllib.parse import quote

from flask import Blueprint, Flask, Response, abort, current_app, g, request
from teppen_auth_core import (
    IssuerKeys,
    RequestRefused,
    SessionStore,
    SignedInUser,
    SignIn,
    WebAnswer,
    WebRequest,
    settings_from_environment,
)

from .caller import is_for_callers
from .web import response

_NAME = "teppen_auth"


def add_sign_in(app: Flask, session_store: SessionStore) -> None:
    """Adds /auth/sign-in, /auth/callback, /auth/me and /auth/sign-out. Which pages ask to sign in is
    up to require_sign_in and get_signed_in_user."""
    settings = settings_from_environment()
    sign_in = SignIn(settings, session_store, IssuerKeys.of(settings.issuer_url))
    blueprint = Blueprint(_NAME, __name__)
    for route in sign_in.routes():
        blueprint.add_url_rule(
            route.path, endpoint=route.path.rsplit("/", 1)[1], view_func=_view(route.answer), methods=[route.method]
        )
    app.register_blueprint(blueprint)
    app.extensions[_NAME] = sign_in


def get_signed_in_user() -> SignedInUser:
    """Who makes the request. Ends it if nobody is signed in: sends who opens a page to sign in."""
    if _NAME not in g:
        sign_in: SignIn = current_app.extensions[_NAME]
        asked = _web_request()
        try:
            setattr(g, _NAME, sign_in.signed_in_user(asked))
        except RequestRefused as e:
            abort(response(sign_in.refuse(asked, e)))
    return g.get(_NAME)


def require_sign_in() -> None:
    """app.before_request(require_sign_in) lets nobody in without signing in; so does that of a
    blueprint, for its pages. The API for other apps (require_scopes) is left to their tokens."""
    if request.blueprint != _NAME and not is_for_callers(request.endpoint):
        get_signed_in_user()


def _view(answer: Callable[[WebRequest], WebAnswer]) -> Callable[[], Response]:
    return lambda: response(answer(_web_request()))


def _web_request() -> WebRequest:
    return WebRequest(
        method=request.method,
        path=quote(request.path),
        query=request.query_string.decode("latin-1"),
        origin=request.headers.get("Origin"),
        accept=request.headers.get("Accept", ""),
        cookies=request.cookies,
    )
