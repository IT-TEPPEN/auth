from functools import lru_cache

from teppen_auth_core import IssuerKeys

from .env import AUTH_APP_HOST, AUTH_APP_PROTOCOL


@lru_cache(maxsize=None)
def issuer_keys() -> IssuerKeys:
    return IssuerKeys(f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/.well-known/jwks.json")
