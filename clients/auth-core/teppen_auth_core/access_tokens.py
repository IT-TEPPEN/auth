import logging
import os
import re
from dataclasses import dataclass
from typing import FrozenSet, Optional, Sequence

import jwt

from .exceptions import AuthenticationServerException
from .issuer_keys import IssuerKeys
from .web import RequestRefused

_logger = logging.getLogger("teppen_auth")

_CLOCK_SKEW_SECONDS = 30


@dataclass(frozen=True)
class Caller:
    """Who calls the app's API: another app, for a person or as one of its system users."""

    client_id: str
    user_id: Optional[int]
    system_user_id: Optional[str]
    scopes: FrozenSet[str]
    jti: str


class AccessTokens:
    """The tokens of the auth app that other apps call the API of this app with."""

    def __init__(self, issuer_url: str, api_identifier: str, keys: IssuerKeys):
        self._issuer_url = issuer_url
        self._api_identifier = api_identifier
        self._keys = keys

    def caller(self, token: Optional[str], scopes: Sequence[str]) -> Caller:
        """Raises RequestRefused unless token has all of the scopes."""
        if not scopes:
            raise Exception("ほかのアプリに提供する API には、必要なスコープを書いてください。例：orders:read")
        if token is None:
            raise RequestRefused(401, "トークンがありません。", (("WWW-Authenticate", "Bearer"),))
        try:
            caller = self._read(token)
        except AuthenticationServerException as e:
            _logger.error("a token cannot be checked: the auth app gives no keys", exc_info=e)
            raise RequestRefused(503, "認証アプリから鍵を取れないため、トークンを確かめられません。")
        except jwt.PyJWTError as e:
            _logger.info("a token was refused: %s", e)
            raise RequestRefused(
                401,
                "トークンの期限が切れています。" if isinstance(e, jwt.ExpiredSignatureError) else "トークンが正しくありません。",
                (("WWW-Authenticate", 'Bearer error="invalid_token"'),),
            )
        if not caller.scopes.issuperset(scopes):
            raise RequestRefused(
                403,
                "トークンのスコープが足りません。",
                (("WWW-Authenticate", f'Bearer error="insufficient_scope", scope="{" ".join(scopes)}"'),),
            )
        return caller

    def _read(self, token: str) -> Caller:
        """Checks the token as the auth app's ADR-020 §3 says."""
        header = jwt.get_unverified_header(token)
        # The auth app signs ID tokens with the same keys.
        if str(header.get("typ")).lower() not in ("at+jwt", "application/at+jwt"):
            raise jwt.InvalidTokenError("not a standard access token")
        key = self._keys.find(str(header.get("kid")))
        if key is None:
            raise jwt.InvalidTokenError("unknown key")
        claims = jwt.decode(
            token,
            key.key,
            algorithms=["RS256"],
            issuer=self._issuer_url,
            audience=self._api_identifier,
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


def access_tokens_from_environment() -> AccessTokens:
    missing = [name for name in ("AUTH_ISSUER_URL", "AUTH_API_IDENTIFIER") if not os.getenv(name)]
    if missing:
        raise Exception(f"ほかのアプリに API を提供するには、環境変数 {'・'.join(missing)} が必要です。")
    issuer_url = os.environ["AUTH_ISSUER_URL"]
    return AccessTokens(issuer_url, os.environ["AUTH_API_IDENTIFIER"], IssuerKeys.of(issuer_url))
