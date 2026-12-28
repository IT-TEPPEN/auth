import base64
import json
import logging
import re
import secrets
from dataclasses import asdict, dataclass
from functools import lru_cache
from html import escape
from typing import Optional
from urllib.parse import urlencode, urlsplit

from fastapi import APIRouter, Depends, HTTPException, Request
from fastapi.responses import HTMLResponse, JSONResponse, RedirectResponse, Response

from .app_session import SESSION_SECONDS, AppSessions, SignedInUser, UserOrganization
from .env import (
    AUTH_APP_HOST,
    AUTH_APP_ID,
    AUTH_APP_PROTOCOL,
    AUTH_APP_URL,
    AUTH_CLIENT_SECRET,
    AUTH_ISSUER_URL,
    AUTH_SESSION_STORE,
)
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .imported import import_variable
from .issuer_keys import issuer_keys
from .oidc import OidcClient, SignInRequest
from .session_store import SessionStore

__all__ = ["SignedInUser", "UserOrganization", "get_signed_in_user", "sign_in_router"]

_logger = logging.getLogger("fastauth")

_SIGN_IN_SECONDS = 600  # the auth app keeps the request as long


@dataclass(frozen=True)
class _SignIn:
    app_url: str
    app_id: str
    client: OidcClient
    sessions: AppSessions

    @property
    def is_https(self) -> bool:
        return self.app_url.startswith("https://")

    @property
    def session_cookie(self) -> str:
        # __Host-: no other host of the domain can set it.
        return f"{'__Host-' if self.is_https else ''}fastauth_{self.app_id}"

    def request_cookie(self, state: str) -> str:
        """One for each sign-in under way, such as those of two tabs."""
        return f"{self.session_cookie}_{state[:16]}"


@lru_cache(maxsize=None)
def _sign_in() -> _SignIn:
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
    client = OidcClient(
        AUTH_ISSUER_URL,
        f"{AUTH_APP_PROTOCOL}://{AUTH_APP_HOST}",
        AUTH_APP_ID,
        AUTH_CLIENT_SECRET,
        f"{AUTH_APP_URL}/auth/callback",
        issuer_keys(),
    )
    store = import_variable("AUTH_SESSION_STORE", AUTH_SESSION_STORE, SessionStore)
    return _SignIn(AUTH_APP_URL, AUTH_APP_ID, client, AppSessions(store, client))


def get_signed_in_user(request: Request) -> SignedInUser:
    """Depends(get_signed_in_user) lets in the people who are signed in to this app."""
    sign_in = _sign_in()
    session_id = request.cookies.get(sign_in.session_cookie)
    if not session_id:
        raise HTTPException(401, "サインインしていません。")
    if request.method not in ("GET", "HEAD", "OPTIONS"):
        _refuse_other_pages(request, sign_in)
    try:
        user = sign_in.sessions.find_user(session_id)
    except AuthenticationServerException as e:
        _logger.error("cannot tell whether a person is still signed in", exc_info=e)
        raise HTTPException(503, "認証アプリに、サインインを確かめられません。")
    if user is None:
        raise HTTPException(401, "サインインしていません。")
    return user


def _refuse_other_pages(request: Request, sign_in: _SignIn) -> None:
    """The browser sends the cookie also with what a page of another app on the domain makes it send."""
    if request.headers.get("Origin") != _origin(sign_in.app_url):
        raise HTTPException(403, "このアプリの画面からの呼び出しではありません。")


def sign_in_router() -> APIRouter:
    """/auth/sign-in, which sends the person to the auth app, and /auth/callback, where they come back;
    /auth/me and /auth/sign-out, for the pages of the app."""
    sign_in = _sign_in()
    router = APIRouter(include_in_schema=False)

    @router.get("/auth/sign-in")
    def start(return_to: str = "/") -> Response:
        request = SignInRequest(secrets.token_urlsafe(32), secrets.token_urlsafe(32), secrets.token_urlsafe(48))
        res = _redirect(sign_in.client.authorization_url(request))
        res.set_cookie(
            sign_in.request_cookie(request.state),
            _encode({**asdict(request), "return_to": _path_of_app(return_to)}),
            max_age=_SIGN_IN_SECONDS,
            secure=sign_in.is_https,
            httponly=True,
            samesite="lax",
        )
        return res

    @router.get("/auth/callback")
    def come_back(request: Request, state: str = "", error: str = "") -> Response:
        cookie = sign_in.request_cookie(state)
        remembered = _decode(request.cookies.get(cookie, ""))
        if remembered is None or not secrets.compare_digest(remembered["state"].encode(), state.encode()):
            return _failed("サインインの途中の情報がありません。時間がたったか、別のブラウザで開いています。", "/")
        return_to = _path_of_app(remembered.pop("return_to"))
        res = _finish(request, SignInRequest(**remembered), error, return_to)
        res.delete_cookie(cookie, secure=sign_in.is_https, httponly=True, samesite="lax")
        return res

    @router.get("/auth/me")
    def me(user: SignedInUser = Depends(get_signed_in_user)) -> Response:
        return JSONResponse(asdict(user), headers={"Cache-Control": "no-store"})

    @router.post("/auth/sign-out")
    def sign_out(request: Request) -> Response:
        """Ends the session, and tells where the page goes to sign out of the auth app too: else the
        next visit would sign the person in again."""
        _refuse_other_pages(request, sign_in)
        next_url = f"{sign_in.app_url}/"
        session_id = request.cookies.get(sign_in.session_cookie)
        if session_id:
            id_token = sign_in.sessions.find_id_token(session_id)
            sign_in.sessions.end(session_id)
            if id_token is not None:
                next_url = sign_in.client.sign_out_url(id_token, next_url)
        res = JSONResponse({"next_url": next_url}, headers={"Cache-Control": "no-store"})
        res.delete_cookie(sign_in.session_cookie, secure=sign_in.is_https, httponly=True, samesite="lax")
        return res

    def _finish(request: Request, asked: SignInRequest, error: str, return_to: str) -> Response:
        if error:
            _logger.warning("the auth app did not sign the person in: %r", error)
            if error == "access_denied":
                return _failed("このアプリへのサインインが許可されませんでした。", return_to)
            return _failed("認証アプリでサインインできませんでした。", return_to)
        try:
            subject, tokens = sign_in.client.exchange(asked, request.url.query)
            session_id = sign_in.sessions.start(subject, tokens)
        except AuthenticationServerException as e:
            _logger.error("a person cannot be signed in", exc_info=e)
            if isinstance(e, RefusedByAuthAppException):
                return _failed("認証アプリが、サインインを受け付けませんでした。", return_to)
            return _failed("認証アプリにつながらないか、答えを確かめられませんでした。", return_to)
        before = request.cookies.get(sign_in.session_cookie)
        if before:
            sign_in.sessions.end(before)
        res = _redirect(f"{_origin(sign_in.app_url)}{return_to}")
        res.set_cookie(
            sign_in.session_cookie,
            session_id,
            max_age=SESSION_SECONDS,
            secure=sign_in.is_https,
            httponly=True,
            samesite="lax",
        )
        return res

    def _failed(why: str, return_to: str) -> Response:
        again = f"{sign_in.app_url}/auth/sign-in?{urlencode({'return_to': return_to})}"
        return HTMLResponse(
            f"""<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>サインインできませんでした</title>
<style>body{{font:15px/1.7 system-ui,sans-serif;color:#0f172a;max-width:560px;margin:0 auto;padding:48px 20px}}</style>
</head><body><h1>サインインできませんでした</h1><p>{escape(why)}</p>
<p><a href="{escape(again)}">もう一度サインインする</a></p></body></html>""",
            status_code=400,
            headers={
                "Cache-Control": "no-store",
                "Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'",
            },
        )

    return router


def _redirect(url: str) -> RedirectResponse:
    return RedirectResponse(url, status_code=303, headers={"Cache-Control": "no-store"})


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
    names = {"state", "nonce", "code_verifier", "return_to"}
    if not isinstance(value, dict) or set(value) != names or not all(isinstance(v, str) for v in value.values()):
        return None
    return value
