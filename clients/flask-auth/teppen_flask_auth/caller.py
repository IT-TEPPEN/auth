from functools import lru_cache, wraps
from typing import Any, Callable, Optional, TypeVar

from flask import abort, current_app, g, request
from teppen_auth_core import AccessTokens, Caller, CallerApiTokens, OtherApi, RequestRefused, access_tokens_from_environment

from .setup_page import NAME as _SETUP
from .web import response

_NAME = "teppen_auth_caller"
_TOKEN = "teppen_auth_caller_token"
_FOR_CALLERS = "_teppen_auth_for_callers"

View = TypeVar("View", bound=Callable[..., Any])


@lru_cache(maxsize=None)
def _access_tokens() -> AccessTokens:
    """One for all views, with the keys of the auth app it keeps."""
    return access_tokens_from_environment()


def require_scopes(scope: str, *more: str) -> Callable[[View], View]:
    """Under @app.route: lets in the other apps whose token has all of the scopes, and nobody else."""
    tokens = _access_tokens()

    def decorate(view: View) -> View:
        @wraps(view)
        def checked(*args: Any, **kwargs: Any) -> Any:
            authorization = request.authorization
            token = authorization.token if authorization and authorization.type == "bearer" else None
            try:
                caller = tokens.caller(token, (scope, *more))
            except RequestRefused as e:
                abort(response(e.answer()))
            setattr(g, _NAME, caller)
            setattr(g, _TOKEN, token)
            return view(*args, **kwargs)

        setattr(checked, _FOR_CALLERS, True)
        return checked  # type: ignore[return-value]

    return decorate


def get_caller() -> Caller:
    """Who calls a view that require_scopes is on."""
    if _NAME not in g:
        raise Exception("get_caller は、require_scopes を付けた関数の中で使ってください。")
    return g.get(_NAME)


def get_api_token_for_caller(api: OtherApi) -> str:
    """The token to call api with as the person the caller calls for, in a view that require_scopes is
    on. Ends the request if there is none."""
    caller = get_caller()
    tokens: Optional[CallerApiTokens] = current_app.extensions.get(_SETUP)
    if tokens is None:
        raise Exception("get_api_token_for_caller を使うアプリには、add_auth_setup も必要です。")
    try:
        return tokens.get(caller, g.get(_TOKEN), api)
    except RequestRefused as e:
        abort(response(e.answer()))


def is_for_callers(endpoint: Optional[str]) -> bool:
    return endpoint is not None and hasattr(current_app.view_functions[endpoint], _FOR_CALLERS)
