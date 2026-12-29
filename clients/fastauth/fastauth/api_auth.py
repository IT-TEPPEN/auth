from functools import lru_cache
from typing import Optional

from teppen_auth_core import SystemUserAuth, SystemUserTokens

from .env import AUTH_SYSTEM_USER_ID
from .registered_app import registered_app

__all__ = ["ApiAuth"]


class ApiAuth(SystemUserAuth):
    """requests' auth= for the API of another app: calls it as a system user of this app.

    api_identifier is the identifier of that API, as the auth app shows it.
    """

    def __init__(self, api_identifier: str, system_user_id: Optional[str] = None):
        super().__init__(system_user_tokens, system_user_id or AUTH_SYSTEM_USER_ID, api_identifier)


@lru_cache(maxsize=None)
def system_user_tokens() -> SystemUserTokens:
    return SystemUserTokens(registered_app())
