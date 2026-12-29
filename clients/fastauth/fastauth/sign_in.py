from functools import lru_cache

from fastapi import APIRouter
from teppen_auth_core import SessionStore, SignIn, SignInSettings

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
from .web import endpoint

__all__ = ["sign_in", "sign_in_router"]


@lru_cache(maxsize=None)
def sign_in() -> SignIn:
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


def sign_in_router() -> APIRouter:
    """/auth/sign-in, which sends the person to the auth app, and /auth/callback, where they come back;
    /auth/me and /auth/sign-out, for the pages of the app."""
    router = APIRouter(include_in_schema=False)
    for route in sign_in().routes():
        router.add_api_route(route.path, endpoint(route.answer), methods=[route.method])
    return router
