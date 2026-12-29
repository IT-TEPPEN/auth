from functools import lru_cache
from typing import Callable

from fastapi import APIRouter, HTTPException, Request
from teppen_auth_core import (
    OtherApi,
    RequestRefused,
    SessionStore,
    SignedInUser,
    SignIn,
    SignInSettings,
    UserOrganization,
)

from .env import (
    AUTH_APP_HOST,
    AUTH_APP_ID,
    AUTH_APP_PROTOCOL,
    AUTH_APP_URL,
    AUTH_CLIENT_SECRET,
    AUTH_ISSUER_URL,
    AUTH_OTHER_APIS,
    AUTH_SESSION_STORE,
)
from .imported import import_variable
from .issuer_keys import issuer_keys
from .web import endpoint, web_request

__all__ = ["OtherApi", "SignedInUser", "UserOrganization", "api_token_for", "get_signed_in_user", "sign_in_router"]


@lru_cache(maxsize=None)
def _sign_in() -> SignIn:
    if (
        AUTH_ISSUER_URL is None
        or AUTH_APP_ID is None
        or AUTH_CLIENT_SECRET is None
        or AUTH_APP_URL is None
        or AUTH_SESSION_STORE is None
    ):
        raise Exception(
            "サインインには、環境変数 AUTH_ISSUER_URL・AUTH_APP_ID・AUTH_CLIENT_SECRET・AUTH_APP_URL・AUTH_SESSION_STORE が必要です。"
        )
    settings = SignInSettings(
        issuer_url=AUTH_ISSUER_URL,
        backchannel_url=f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}",
        app_id=AUTH_APP_ID,
        client_secret=AUTH_CLIENT_SECRET,
        app_url=AUTH_APP_URL,
    )
    return SignIn(
        settings,
        import_variable("AUTH_SESSION_STORE", AUTH_SESSION_STORE, SessionStore),
        issuer_keys(),
        [] if AUTH_OTHER_APIS is None else import_variable("AUTH_OTHER_APIS", AUTH_OTHER_APIS, list),
    )


def get_signed_in_user(request: Request) -> SignedInUser:
    """Depends(get_signed_in_user) lets in the people who are signed in to this app."""
    try:
        return _sign_in().signed_in_user(web_request(request))
    except RequestRefused as e:
        raise HTTPException(e.status, e.message)


def api_token_for(api: OtherApi) -> Callable[[Request], str]:
    """Depends(api_token_for(api)) is the token to call api with as the person who is signed in. api is
    in AUTH_OTHER_APIS."""

    def api_token(request: Request) -> str:
        try:
            return _sign_in().api_token(web_request(request), api)
        except RequestRefused as e:
            raise HTTPException(e.status, e.message)

    return api_token


def sign_in_router() -> APIRouter:
    """/auth/sign-in, which sends the person to the auth app, and /auth/callback, where they come back;
    /auth/me and /auth/sign-out, for the pages of the app."""
    router = APIRouter(include_in_schema=False)
    for route in _sign_in().routes():
        router.add_api_route(route.path, endpoint(route.answer), methods=[route.method])
    return router
