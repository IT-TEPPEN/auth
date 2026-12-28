from dataclasses import dataclass
from typing import Any, Callable, Dict, Tuple

import jwt
import requests
from authlib.common.errors import AuthlibBaseError
from authlib.integrations.requests_client import OAuth2Session

from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .issuer_keys import IssuerKeys
from .trace import trace_headers

_CLOCK_SKEW_SECONDS = 30


@dataclass(frozen=True)
class SignInRequest:
    """What the app remembers while the person is at the auth app."""

    state: str
    nonce: str
    code_verifier: str


@dataclass(frozen=True)
class Tokens:
    access_token: str
    refresh_token: str


class OidcClient:
    """This app as a client of the auth app's single sign-on (the auth app's ADR-010 §2)."""

    def __init__(
        self,
        issuer_url: str,
        # Where this server reaches the auth app; browsers go to issuer_url.
        backchannel_url: str,
        client_id: str,
        client_secret: str,
        redirect_uri: str,
        keys: IssuerKeys,
    ):
        self._issuer_url = issuer_url
        self._backchannel_url = backchannel_url
        self._client_id = client_id
        self._client_secret = client_secret
        self._redirect_uri = redirect_uri
        self._keys = keys

    def authorization_url(self, request: SignInRequest) -> str:
        url, _ = self._session().create_authorization_url(
            f"{self._issuer_url}/oauth2/authorize",
            state=request.state,
            nonce=request.nonce,
            code_verifier=request.code_verifier,
        )
        return url

    def exchange(self, request: SignInRequest, query: str) -> Tuple[str, Tokens]:
        """query is what the auth app sent the person back with. Returns the sub and the tokens of who
        signed in for request."""
        answer = self._token_answer(
            lambda session, **options: session.fetch_token(
                authorization_response=f"{self._redirect_uri}?{query}",
                state=request.state,
                code_verifier=request.code_verifier,
                **options,
            )
        )
        return self._subject(str(answer.get("id_token")), request.nonce), _tokens(answer)

    def refresh(self, refresh_token: str) -> Tokens:
        return _tokens(
            self._token_answer(
                lambda session, **options: session.fetch_token(
                    grant_type="refresh_token", refresh_token=refresh_token, **options
                )
            )
        )

    def user_info(self, access_token: str) -> Dict[str, Any]:
        try:
            res = requests.get(
                f"{self._backchannel_url}/oauth2/userinfo",
                headers={"Authorization": f"Bearer {access_token}", **trace_headers()},
                timeout=10,
                allow_redirects=False,
            )
            claims = res.json()
        except requests.RequestException as e:  # no answer, or not JSON
            raise AuthenticationServerException("Authentication server error") from e
        if res.status_code != 200 or not isinstance(claims, dict):
            raise AuthenticationServerException(f"Authentication server error: {res.status_code}")
        return claims

    def _session(self) -> OAuth2Session:
        return OAuth2Session(
            self._client_id,
            self._client_secret,
            scope="openid profile email",
            redirect_uri=self._redirect_uri,
            code_challenge_method="S256",
        )

    def _token_answer(self, fetch: Callable[..., Dict[str, Any]]) -> Dict[str, Any]:
        with self._session() as session:
            session.headers.update(trace_headers())
            try:
                answer = fetch(
                    session, url=f"{self._backchannel_url}/oauth2/token", timeout=10, allow_redirects=False
                )
            except AuthlibBaseError as e:
                raise RefusedByAuthAppException(e.error or "", e.description or "") from e
            except (requests.RequestException, ValueError) as e:
                raise AuthenticationServerException("Authentication server error") from e
        return answer

    def _subject(self, id_token: str, nonce: str) -> str:
        try:
            header = jwt.get_unverified_header(id_token)
            # The auth app signs access tokens with the same keys.
            if str(header.get("typ", "JWT")).upper() != "JWT":
                raise jwt.InvalidTokenError("not an ID token")
            key = self._keys.find(str(header.get("kid")))
            if key is None:
                raise jwt.InvalidTokenError("unknown key")
            claims = jwt.decode(
                id_token,
                key.key,
                algorithms=["RS256"],
                issuer=self._issuer_url,
                audience=self._client_id,
                leeway=_CLOCK_SKEW_SECONDS,
                options={"require": ["iss", "sub", "aud", "exp", "iat", "nonce"]},
            )
            if claims["nonce"] != nonce:
                raise jwt.InvalidTokenError("another nonce")
            return str(claims["sub"])
        except jwt.PyJWTError as e:
            raise AuthenticationServerException(f"Authentication server error: ID token: {e}") from e


def _tokens(answer: Dict[str, Any]) -> Tokens:
    access_token, refresh_token = answer.get("access_token"), answer.get("refresh_token")
    if not isinstance(access_token, str) or not isinstance(refresh_token, str):
        raise AuthenticationServerException("Authentication server error: not tokens")
    return Tokens(access_token, refresh_token)
