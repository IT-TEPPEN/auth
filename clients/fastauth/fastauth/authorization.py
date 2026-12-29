from functools import lru_cache
from typing import Any, Callable, NoReturn, Optional, Sequence, Type, TypeVar, Union, overload

from fastapi import HTTPException, Request, Security
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer
from teppen_auth_core import AccessTokens, Admission, Authorizer, CallerApiTokens, Person, RequestRefused, WebRequest

from .env import AUTH_API_IDENTIFIER, AUTH_CLIENT_SECRET, AUTH_ISSUER_URL, AUTH_KEY_STORE
from .issuer_keys import issuer_keys
from .registered_app import registered_app
from .sign_in import sign_in
from .web import web_request

__all__ = ["authorize"]

A = TypeVar("A")
B = TypeVar("B")


@overload
def authorize(kind: Type[A], /, *, scopes: Sequence[str] = ()) -> Callable[..., A]: ...
@overload
def authorize(kind: Type[A], other: Type[B], /, *, scopes: Sequence[str]) -> Callable[..., Union[A, B]]: ...
def authorize(*kinds: type, scopes: Sequence[str] = ()) -> Callable[..., Any]:
    """Depends(authorize(Person)) lets in the people who are signed in to this app, and is who they are.
    With scopes also those another app calls for, if its token has all of the scopes. SystemUser lets in
    the system users of other apps. Nobody else gets in."""
    admission = Admission.of(kinds, scopes)
    if scopes and AUTH_API_IDENTIFIER is None:
        raise Exception("scopes を書いてほかのアプリを通すには、環境変数 AUTH_ISSUER_URL と AUTH_API_IDENTIFIER が必要です。")
    if Person in kinds and not scopes and AUTH_CLIENT_SECRET is None:
        raise Exception("画面から来た人を通すには、サインインの環境変数（AUTH_CLIENT_SECRET など）が必要です。")

    def who(request: Request) -> Any:
        return _authorizer().authorize(web_request(request), admission)

    # The document of the API says that it takes a token.
    def who_with_token(
        request: Request,
        _: Optional[HTTPAuthorizationCredentials] = Security(HTTPBearer(auto_error=False), scopes=list(scopes)),
    ) -> Any:
        return who(request)

    return who_with_token if scopes else who


@lru_cache(maxsize=None)
def _authorizer() -> Authorizer:
    """At the first request, as the stores can be in modules that import this one's."""
    return Authorizer(
        None if AUTH_CLIENT_SECRET is None else sign_in(),
        None
        if AUTH_API_IDENTIFIER is None or AUTH_ISSUER_URL is None
        else AccessTokens(AUTH_ISSUER_URL, AUTH_API_IDENTIFIER, issuer_keys()),
        None if AUTH_KEY_STORE is None else CallerApiTokens(registered_app()),
        _stop,
    )


def _stop(_: WebRequest, refused: RequestRefused) -> NoReturn:
    raise HTTPException(refused.status, refused.message, headers=dict(refused.headers))
