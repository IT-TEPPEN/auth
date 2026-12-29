from functools import lru_cache
from typing import Callable, Optional

from fastapi import Depends, HTTPException
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer, SecurityScopes
from teppen_auth_core import AccessTokens, Caller, CallerApiTokens, OtherApi, RequestRefused

from .env import AUTH_API_IDENTIFIER, AUTH_ISSUER_URL
from .issuer_keys import issuer_keys
from .registered_app import registered_app

__all__ = ["Caller", "api_token_for_caller", "get_caller"]


def get_caller(
    required: SecurityScopes,
    authorization: Optional[HTTPAuthorizationCredentials] = Depends(HTTPBearer(auto_error=False)),
) -> Caller:
    """Security(get_caller, scopes=[...]) lets in the callers whose token has all of the scopes."""
    if AUTH_API_IDENTIFIER is None or AUTH_ISSUER_URL is None:
        raise Exception("get_caller には、環境変数 AUTH_ISSUER_URL と AUTH_API_IDENTIFIER が必要です。")
    tokens = AccessTokens(AUTH_ISSUER_URL, AUTH_API_IDENTIFIER, issuer_keys())
    try:
        return tokens.caller(authorization and authorization.credentials, required.scopes)
    except RequestRefused as e:
        raise HTTPException(e.status, e.message, headers=dict(e.headers))


@lru_cache(maxsize=None)
def _caller_api_tokens() -> CallerApiTokens:
    return CallerApiTokens(registered_app())


def api_token_for_caller(api: OtherApi) -> Callable[..., str]:
    """Security(api_token_for_caller(api), scopes=[...]) lets in the callers get_caller would, and is
    the token to call api with as the person they call for."""
    tokens = _caller_api_tokens()

    def api_token(
        caller: Caller = Depends(get_caller),
        authorization: HTTPAuthorizationCredentials = Depends(HTTPBearer(auto_error=False)),
    ) -> str:
        try:
            return tokens.get(caller, authorization.credentials, api)
        except RequestRefused as e:
            raise HTTPException(e.status, e.message, headers=dict(e.headers))

    return api_token
