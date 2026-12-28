import logging
import re
from dataclasses import dataclass
from typing import FrozenSet, Optional

import jwt
from fastapi import Depends, HTTPException
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer, SecurityScopes

from .env import AUTH_API_IDENTIFIER, AUTH_APP_HOST, AUTH_APP_PROTOCOL, AUTH_ISSUER_URL
from .exceptions import AuthenticationServerException
from .issuer_keys import IssuerKeys

__all__ = ["Caller", "get_caller"]

_logger = logging.getLogger("fastauth")
_keys = IssuerKeys(f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}/.well-known/jwks.json")

_CLOCK_SKEW_SECONDS = 30


@dataclass(frozen=True)
class Caller:
    """Who calls the app's API: another app, for a person or as one of its system users."""

    client_id: str
    user_id: Optional[int]
    system_user_id: Optional[str]
    scopes: FrozenSet[str]
    jti: str


def get_caller(
    required: SecurityScopes,
    authorization: Optional[HTTPAuthorizationCredentials] = Depends(HTTPBearer(auto_error=False)),
) -> Caller:
    """Security(get_caller, scopes=[...]) lets in the callers whose token has all of the scopes."""
    if AUTH_API_IDENTIFIER is None or AUTH_ISSUER_URL is None:
        raise Exception("get_caller には、環境変数 AUTH_ISSUER_URL と AUTH_API_IDENTIFIER が必要です。")
    if not required.scopes:
        raise Exception("get_caller には、必要なスコープを書いてください。例：Security(get_caller, scopes=[\"orders:read\"])")
    if authorization is None:
        raise HTTPException(401, "トークンがありません。", headers={"WWW-Authenticate": "Bearer"})
    try:
        caller = _read(authorization.credentials, AUTH_ISSUER_URL, AUTH_API_IDENTIFIER)
    except AuthenticationServerException as e:
        _logger.error("a token cannot be checked: the auth app gives no keys", exc_info=e)
        raise HTTPException(503, "認証アプリから鍵を取れないため、トークンを確かめられません。")
    except jwt.PyJWTError as e:
        _logger.info("a token was refused: %s", e)
        raise HTTPException(
            401,
            "トークンの期限が切れています。" if isinstance(e, jwt.ExpiredSignatureError) else "トークンが正しくありません。",
            headers={"WWW-Authenticate": 'Bearer error="invalid_token"'},
        )
    if not caller.scopes.issuperset(required.scopes):
        raise HTTPException(
            403,
            "トークンのスコープが足りません。",
            headers={"WWW-Authenticate": f'Bearer error="insufficient_scope", scope="{required.scope_str}"'},
        )
    return caller


def _read(token: str, issuer: str, audience: str) -> Caller:
    """Checks the token as the auth app's ADR-020 §3 says."""
    header = jwt.get_unverified_header(token)
    # The auth app signs ID tokens with the same keys.
    if str(header.get("typ")).lower() not in ("at+jwt", "application/at+jwt"):
        raise jwt.InvalidTokenError("not a standard access token")
    key = _keys.find(str(header.get("kid")))
    if key is None:
        raise jwt.InvalidTokenError("unknown key")
    claims = jwt.decode(
        token,
        key.key,
        algorithms=["RS256"],
        issuer=issuer,
        audience=audience,
        leeway=_CLOCK_SKEW_SECONDS,
        options={"require": ["iss", "sub", "aud", "exp", "iat", "jti", "client_id"]},
    )
    subject, client_id, jti, scope = claims["sub"], claims["client_id"], claims["jti"], claims.get("scope", "")
    if not all(isinstance(value, str) for value in (subject, client_id, jti, scope)):
        raise jwt.InvalidTokenError("a claim is not a string")
    is_user = re.fullmatch("[1-9][0-9]*", subject) is not None
    if not is_user and not subject.startswith("sysuser-"):
        raise jwt.InvalidTokenError("sub is neither a user nor a system user")
    return Caller(
        client_id=client_id,
        user_id=int(subject) if is_user else None,
        system_user_id=None if is_user else subject,
        scopes=frozenset(scope.split()),
        jti=jti,
    )
