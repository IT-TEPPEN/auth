import base64
import json
import logging
import os
import re
import secrets
from dataclasses import asdict, dataclass
from html import escape
from http.cookies import SimpleCookie
from typing import Dict, Optional, Sequence, Tuple
from urllib.parse import parse_qsl, quote, urlencode, urlsplit

from .api_tokens import ApiTokens
from .app_session import SESSION_SECONDS, AppSessions, Session, SignedInUser
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .issuer_keys import IssuerKeys
from .oidc import OidcClient, SignInRequest
from .other_api import OtherApi
from .session_store import SessionStore
from .web import RequestRefused, Route, WebAnswer, WebRequest, json_answer

_logger = logging.getLogger("teppen_auth")

_SIGN_IN_SECONDS = 600  # the auth app keeps the request as long
_IN_URLS = "%:/?#[]@!$&'()*+,;="  # a header holds no other letters (RFC 3986 §2.2)


@dataclass(frozen=True)
class SignInSettings:
    issuer_url: str
    # Where this server reaches the auth app; browsers go to issuer_url.
    backchannel_url: str
    app_id: str
    client_secret: str
    # This app's own URL, as browsers see it.
    app_url: str

    def __post_init__(self) -> None:
        url = urlsplit(self.app_url)
        if (
            url.scheme not in ("http", "https")
            or not url.hostname
            or url.query
            or url.fragment
            or self.app_url.endswith("/")
        ):
            raise Exception(
                f"環境変数 AUTH_APP_URL は、http か https の URL を、末尾の / なしで設定してください: {self.app_url}"
            )


def settings_from_environment() -> SignInSettings:
    names = ("AUTH_ISSUER_URL", "AUTH_APP_ID", "AUTH_CLIENT_SECRET", "AUTH_APP_URL")
    missing = [name for name in names if not os.getenv(name)]
    if missing:
        raise Exception(f"サインインには、環境変数 {'・'.join(missing)} が必要です。")
    issuer_url, app_id, client_secret, app_url = (os.environ[name] for name in names)
    return SignInSettings(issuer_url, issuer_url, app_id, client_secret, app_url)


class SignIn:
    """People sign in to this app with the auth app, as clients/contract/README.md says."""

    def __init__(
        self, settings: SignInSettings, store: SessionStore, keys: IssuerKeys, other_apis: Sequence[OtherApi] = ()
    ):
        self._app_url = settings.app_url
        self._is_https = settings.app_url.startswith("https://")
        # __Host-: no other host of the domain can set it.
        self._session_cookie = f"{'__Host-' if self._is_https else ''}teppen_auth_{settings.app_id}"
        self._client = OidcClient(
            settings.issuer_url,
            settings.backchannel_url,
            settings.app_id,
            settings.client_secret,
            f"{settings.app_url}/auth/callback",
            keys,
            other_apis,
        )
        self._sessions = AppSessions(store, self._client)
        self._other_apis = frozenset(other_apis)
        self._api_tokens = ApiTokens(self._client.trade)

    def routes(self) -> Tuple[Route, ...]:
        """What the framework serves, right under the app's URL."""
        return (
            Route("GET", "/auth/sign-in", self._start),
            Route("GET", "/auth/callback", self._come_back),
            Route("GET", "/auth/me", self._me),
            Route("POST", "/auth/sign-out", self._sign_out),
        )

    def signed_in_user(self, request: WebRequest) -> SignedInUser:
        """Raises RequestRefused unless a person signed in to this app may make the request."""
        return self._session(request).user

    def api_token(self, request: WebRequest, api: OtherApi) -> str:
        """The token to call api with as the person who makes the request. Raises RequestRefused also if
        there is none to have."""
        if api not in self._other_apis:
            raise ValueError(f"{api} は、サインインのときに頼む API に入っていません。")
        session = self._session(request)
        try:
            try:
                return self._api_tokens.get(session.access_token, api)
            except RefusedByAuthAppException as e:
                if e.error != "invalid_request":
                    raise
            # The access token is no longer taken: the sign-in may be over.
            return self._api_tokens.get(self._session(request, session.access_token).access_token, api)
        except AuthenticationServerException as e:
            _logger.error("no token for %s", api.identifier, exc_info=e)
            if isinstance(e, RefusedByAuthAppException) and e.error == "invalid_target":
                raise RequestRefused(403, "このアプリは、あなたの代わりにほかのアプリを使うことを許されていません。")
            raise RequestRefused(503, "認証アプリから、ほかのアプリを使うためのトークンを取れません。")

    def _session(self, request: WebRequest, refused_token: Optional[str] = None) -> Session:
        session_id = request.cookies.get(self._session_cookie)
        if not session_id:
            raise RequestRefused(401, "サインインしていません。")
        if request.method not in ("GET", "HEAD", "OPTIONS"):
            self._refuse_other_pages(request)
        try:
            session = self._sessions.find(session_id, refused_token)
        except AuthenticationServerException as e:
            _logger.error("cannot tell whether a person is still signed in", exc_info=e)
            raise RequestRefused(503, "認証アプリに、サインインを確かめられません。")
        if session is None:
            raise RequestRefused(401, "サインインしていません。")
        return session

    def refuse(self, request: WebRequest, refused: RequestRefused) -> WebAnswer:
        """The answer of a server that makes its own pages: who opens one is sent to sign in."""
        if refused.status == 401 and request.method == "GET" and request.shows_a_page():
            return_to = f"{request.path}?{request.query}" if request.query else request.path
            return _redirect(f"{self._app_url}/auth/sign-in?{urlencode({'return_to': return_to})}")
        return refused.answer()

    def _refuse_other_pages(self, request: WebRequest) -> None:
        """The browser sends the cookie also with what a page of another app on the domain makes it send."""
        if request.origin != _origin(self._app_url):
            raise RequestRefused(403, "このアプリの画面からの呼び出しではありません。")

    def _start(self, request: WebRequest) -> WebAnswer:
        return_to = _path_of_app(_parameters(request).get("return_to", "/"))
        asked = SignInRequest(
            secrets.token_urlsafe(32), secrets.token_urlsafe(32), secrets.token_urlsafe(48), self._client.asks_for
        )
        return _redirect(
            self._client.authorization_url(asked),
            self._cookie(
                self._request_cookie(asked.state), _encode({**asdict(asked), "return_to": return_to}), _SIGN_IN_SECONDS
            ),
        )

    def _come_back(self, request: WebRequest) -> WebAnswer:
        parameters = _parameters(request)
        state = parameters.get("state", "")
        cookie = self._request_cookie(state)
        remembered = _decode(request.cookies.get(cookie, ""))
        if remembered is None or not secrets.compare_digest(remembered["state"].encode(), state.encode()):
            return self._failed("サインインの途中の情報がありません。時間がたったか、別のブラウザで開いています。", "/")
        return_to = _path_of_app(remembered.pop("return_to"))
        answer = self._finish(request, SignInRequest(**remembered), parameters.get("error"), return_to)
        return WebAnswer(answer.status, (*answer.headers, self._cookie(cookie, "", 0)), answer.body)

    def _finish(self, request: WebRequest, asked: SignInRequest, error: Optional[str], return_to: str) -> WebAnswer:
        if error:
            _logger.warning("the auth app did not sign the person in: %r", error)
            if error == "access_denied":
                return self._failed("このアプリへのサインインが許可されませんでした。", return_to)
            return self._failed("認証アプリでサインインできませんでした。", return_to)
        try:
            subject, tokens = self._client.exchange(asked, request.query)
            session_id = self._sessions.start(subject, tokens, asked.asked_for)
        except AuthenticationServerException as e:
            _logger.error("a person cannot be signed in", exc_info=e)
            if isinstance(e, RefusedByAuthAppException):
                return self._failed("認証アプリが、サインインを受け付けませんでした。", return_to)
            return self._failed("認証アプリにつながらないか、答えを確かめられませんでした。", return_to)
        before = request.cookies.get(self._session_cookie)
        if before:
            self._sessions.end(before)
        return _redirect(
            f"{_origin(self._app_url)}{quote(return_to, safe=_IN_URLS)}",
            self._cookie(self._session_cookie, session_id, SESSION_SECONDS),
        )

    def _me(self, request: WebRequest) -> WebAnswer:
        try:
            return json_answer(200, asdict(self.signed_in_user(request)))
        except RequestRefused as e:
            return e.answer()

    def _sign_out(self, request: WebRequest) -> WebAnswer:
        """Ends the session, and tells where the page goes to sign out of the auth app too: else the
        next visit would sign the person in again."""
        try:
            self._refuse_other_pages(request)
        except RequestRefused as e:
            return e.answer()
        next_url = f"{self._app_url}/"
        session_id = request.cookies.get(self._session_cookie)
        if session_id:
            id_token = self._sessions.find_id_token(session_id)
            self._sessions.end(session_id)
            if id_token is not None:
                next_url = self._client.sign_out_url(id_token, next_url)
        forget = self._cookie(self._session_cookie, "", 0)
        return _redirect(next_url, forget) if request.shows_a_page() else json_answer(200, {"next_url": next_url}, forget)

    def _request_cookie(self, state: str) -> str:
        """One for each sign-in under way, such as those of two tabs."""
        return f"{self._session_cookie}_{state[:16]}"

    def _cookie(self, name: str, value: str, max_age: int) -> Tuple[str, str]:
        """The header that sets the cookie; max_age 0 deletes it."""
        cookie: SimpleCookie = SimpleCookie()
        cookie[name] = value
        cookie[name].update(
            {"max-age": max_age, "path": "/", "secure": self._is_https, "httponly": True, "samesite": "lax"}
        )
        return "Set-Cookie", cookie[name].OutputString()

    def _failed(self, why: str, return_to: str) -> WebAnswer:
        again = f"{self._app_url}/auth/sign-in?{urlencode({'return_to': return_to})}"
        return WebAnswer(
            400,
            (
                ("Content-Type", "text/html; charset=utf-8"),
                ("Cache-Control", "no-store"),
                (
                    "Content-Security-Policy",
                    "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'",
                ),
            ),
            f"""<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>サインインできませんでした</title>
<style>body{{font:15px/1.7 system-ui,sans-serif;color:#0f172a;max-width:560px;margin:0 auto;padding:48px 20px}}</style>
</head><body><h1>サインインできませんでした</h1><p>{escape(why)}</p>
<p><a href="{escape(again)}">もう一度サインインする</a></p></body></html>""",
        )


def _parameters(request: WebRequest) -> Dict[str, str]:
    return dict(parse_qsl(request.query, keep_blank_values=True))


def _redirect(url: str, *headers: Tuple[str, str]) -> WebAnswer:
    return WebAnswer(303, (("Location", url), ("Cache-Control", "no-store"), *headers))


def _path_of_app(return_to: str) -> str:
    """return_to if it is a path of this app, or else its top: a link may not lead to another site."""
    # Browsers read \ as /, and drop control characters.
    if re.fullmatch(r"/(?![/\\])[^\\\x00-\x20\x7f]{0,1500}", return_to):
        return return_to
    return "/"


def _origin(url: str) -> str:
    """As browsers write it in the Origin header (RFC 6454 §6.2)."""
    parts = urlsplit(url)
    port = "" if parts.port in (None, {"http": 80, "https": 443}[parts.scheme]) else f":{parts.port}"
    return f"{parts.scheme}://{(parts.hostname or '')}{port}"


def _encode(value: dict) -> str:
    return base64.urlsafe_b64encode(json.dumps(value).encode()).decode()


def _decode(cookie: str) -> Optional[dict]:
    try:
        value = json.loads(base64.urlsafe_b64decode(cookie))
    except ValueError:
        return None
    names = {"state", "nonce", "code_verifier", "asked_for", "return_to"}
    if not isinstance(value, dict) or set(value) != names or not all(isinstance(v, str) for v in value.values()):
        return None
    return value
