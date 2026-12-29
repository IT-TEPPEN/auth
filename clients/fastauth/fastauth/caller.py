from typing import Optional

from fastapi import Depends, HTTPException
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer, SecurityScopes
from teppen_auth_core import AccessTokens, Caller, RequestRefused

from .env import AUTH_API_IDENTIFIER, AUTH_ISSUER_URL
from .issuer_keys import issuer_keys

__all__ = ["Caller", "get_caller"]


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
