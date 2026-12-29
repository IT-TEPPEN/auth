from functools import lru_cache, wraps
from typing import Any, Callable, Concatenate, NoReturn, Optional, ParamSpec, Sequence, Type, TypeVar, Union, overload

from flask import abort, current_app
from teppen_auth_core import (
    AccessTokens,
    Admission,
    Authorizer,
    RequestRefused,
    WebRequest,
    access_tokens_from_environment,
)

from .setup_page import NAME as _SETUP
from .sign_in import NAME as _SIGN_IN
from .sign_in import let_decide
from .web import response, web_request

A = TypeVar("A")
B = TypeVar("B")
P = ParamSpec("P")
R = TypeVar("R")


@lru_cache(maxsize=None)
def _access_tokens() -> AccessTokens:
    """One for all views, with the keys of the auth app it keeps."""
    return access_tokens_from_environment()


@overload
def authorize(
    kind: Type[A], /, *, scopes: Sequence[str] = ()
) -> Callable[[Callable[Concatenate[A, P], R]], Callable[P, R]]: ...
@overload
def authorize(
    kind: Type[A], other: Type[B], /, *, scopes: Sequence[str]
) -> Callable[[Callable[Concatenate[Union[A, B], P], R]], Callable[P, R]]: ...
def authorize(*kinds: type, scopes: Sequence[str] = ()) -> Any:
    """Under @app.route or a callback of Dash: gives the function who makes the request, before its other
    arguments. authorize(Person) lets in the people who are signed in to this app; with scopes also those
    another app calls for, if its token has all of the scopes. SystemUser lets in the system users of
    other apps. Nobody else gets in."""
    admission = Admission.of(kinds, scopes)
    tokens = _access_tokens() if scopes else None

    def decorate(view: Callable[..., Any]) -> Callable[..., Any]:
        @wraps(view)
        def authorized(*args: Any, **kwargs: Any) -> Any:
            extensions = current_app.extensions
            authorizer = Authorizer(extensions.get(_SIGN_IN), tokens, extensions.get(_SETUP), _stop)
            return view(authorizer.authorize(web_request(), admission), *args, **kwargs)

        return let_decide(authorized)

    return decorate


def _stop(request: WebRequest, refused: RequestRefused) -> NoReturn:
    sign_in = current_app.extensions.get(_SIGN_IN)
    abort(response(refused.answer() if sign_in is None else sign_in.refuse(request, refused)))
