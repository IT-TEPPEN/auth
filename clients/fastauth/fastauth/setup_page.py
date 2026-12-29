from fastapi import APIRouter
from teppen_auth_core import SetupPage

from .registered_app import registered_app
from .web import endpoint


def auth_setup_router() -> APIRouter:
    """/auth-setup, which shows whether the app is approved, and /auth-setup/jwks.json, from which the
    auth app takes the key when an owner requests the approval."""
    router = APIRouter(include_in_schema=False)
    for route in SetupPage(registered_app()).routes():
        router.add_api_route(route.path, endpoint(route.answer), methods=[route.method])
    return router
