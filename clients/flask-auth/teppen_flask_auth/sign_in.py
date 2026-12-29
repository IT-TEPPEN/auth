from typing import Any, Callable, Optional, Sequence, TypeVar

from flask import Blueprint, Flask, abort, current_app, request
from teppen_auth_core import (
    IssuerKeys,
    OtherApi,
    RequestRefused,
    SessionStore,
    SignIn,
    settings_from_environment,
)

from .setup_page import NAME as _SETUP
from .web import response, view, web_request

NAME = "teppen_auth"
_DECIDES = "_teppen_auth_decides"

View = TypeVar("View", bound=Callable[..., Any])


def add_sign_in(app: Flask, session_store: SessionStore, other_apis: Sequence[OtherApi] = ()) -> None:
    """Adds /auth/sign-in, /auth/callback, /auth/me and /auth/sign-out. Which pages ask to sign in is
    up to require_sign_in and authorize. other_apis are those a Person can have tokens for."""
    settings = settings_from_environment()
    sign_in = SignIn(settings, session_store, IssuerKeys.of(settings.issuer_url), other_apis)
    blueprint = Blueprint(NAME, __name__)
    for route in sign_in.routes():
        blueprint.add_url_rule(
            route.path, endpoint=route.path.rsplit("/", 1)[1], view_func=view(route.answer), methods=[route.method]
        )
    app.register_blueprint(blueprint)
    app.extensions[NAME] = sign_in


def require_sign_in() -> None:
    """app.before_request(require_sign_in) lets nobody in without signing in; so does that of a
    blueprint, for its pages. A function with authorize decides itself whom it lets in."""
    if request.blueprint in (NAME, _SETUP) or _decides(request.endpoint):
        return
    sign_in: SignIn = current_app.extensions[NAME]
    asked = web_request()
    try:
        sign_in.profile(asked)
    except RequestRefused as e:
        abort(response(sign_in.refuse(asked, e)))


def let_decide(view: View) -> View:
    """Leaves to view whom it lets in."""
    setattr(view, _DECIDES, True)
    return view


def _decides(endpoint: Optional[str]) -> bool:
    return endpoint is not None and hasattr(current_app.view_functions[endpoint], _DECIDES)
