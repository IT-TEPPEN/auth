import logging
from html import escape
from typing import Optional

from fastapi import APIRouter
from fastapi.responses import HTMLResponse, RedirectResponse, Response

from .app_key import AppKey
from .approval import AppApproval, ApprovalState
from .env import AUTH_APP_ID, AUTH_ISSUER_URL
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .key_store import KeyStore, file_key_store

_logger = logging.getLogger("fastauth")

_FAILURES = {
    "access_denied": "管理者が、前の申し込みを断りました。",
    "expired_token": "前の申し込みは、期限が切れました。",
    "invalid_grant": "前の申し込みは、認証アプリに残っていません。",
}

_START = '<form method="post"><button{style}>{label}</button></form>'


def auth_setup_router(key_store: Optional[KeyStore] = None) -> APIRouter:
    """/auth-setup, where an owner of the app has its key approved by the auth app.

    It needs no sign-in: the auth app checks who requests the approval, and the key is always this
    app's own.
    """
    if AUTH_APP_ID is None or AUTH_ISSUER_URL is None:
        raise Exception("auth_setup_router には、環境変数 AUTH_ISSUER_URL と AUTH_APP_ID が必要です。")
    app_id, issuer_url = AUTH_APP_ID, AUTH_ISSUER_URL
    approval = AppApproval(app_id, issuer_url, key_store or file_key_store())
    router = APIRouter(include_in_schema=False)

    def page(error: Optional[str] = None) -> HTMLResponse:
        return HTMLResponse(
            _page(app_id, issuer_url, approval.state(), error),
            status_code=502 if error else 200,
            headers={
                "Cache-Control": "no-store",
                "Content-Security-Policy": "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'",
            },
        )

    @router.get("/auth-setup")
    def show() -> Response:
        try:
            approval.refresh()
        except (AuthenticationServerException, RefusedByAuthAppException) as e:
            return page(_explain(e))
        return page()

    @router.post("/auth-setup")
    def start() -> Response:
        try:
            approval.start()
        except (AuthenticationServerException, RefusedByAuthAppException) as e:
            return page(_explain(e))
        registration = approval.state().registration
        return RedirectResponse(registration.verification_url if registration else "auth-setup", status_code=303)

    return router


def _explain(e: Exception) -> str:
    _logger.warning("the auth app did not answer about the approval", exc_info=e)
    if isinstance(e, RefusedByAuthAppException):
        return f"認証アプリに断られました。AUTH_APP_ID・AUTH_ISSUER_URL と、サーバーの時刻を確かめてください。（{e}）"
    return "認証アプリにつながりませんでした。JWKS_ENDPOINT のホストに、このアプリのサーバーからつながるか確かめてください。"


def _page(app_id: str, issuer_url: str, state: ApprovalState, error: Optional[str]) -> str:
    waiting = state.registration
    if waiting is not None:
        badge, body = ("amber", "承認待ち"), f"""
<p>認証アプリの画面で、アプリの持ち主がリポジトリの URL を入れて申し込んでください。申し込んだあとは、管理者が決めるのを待ちます。</p>
<p><a class="button" href="{escape(waiting.verification_url)}" target="_blank" rel="noreferrer">認証アプリの画面を開く</a></p>
{_key("申し込む鍵の指紋", waiting.private_key)}
<p class="hint">認証アプリの画面に出る「鍵の指紋」と同じか、確かめてください。決まると、この画面は自動で変わります。</p>"""
        if state.approved_key is not None:
            body += '<p class="hint">承認されるまで、いまの鍵を使います。</p>'
    elif state.approved_key is not None:
        badge, body = ("green", "承認済み"), f"""
<p>管理者がこのアプリを承認しました。することはありません。</p>
{_key("鍵の指紋", state.approved_key)}
{_START.format(style=' class="secondary"', label="鍵を作り直す")}
<p class="hint">承認を外されたときや、鍵がもれたときに使います。もう一度、承認が要ります。</p>"""
    else:
        badge, body = ("gray", "承認前"), f"""
<p>このアプリが認証アプリの API を呼ぶには、管理者の承認が要ります。押すと、このアプリの中で鍵を作り、公開鍵だけを認証アプリに送って、認証アプリの画面に移ります。</p>
{_START.format(style="", label="承認を申し込む")}
<p class="hint">申し込めるのは、認証アプリに登録したアプリの持ち主だけです。</p>"""
    notes = [_FAILURES[state.failure]] if state.failure else []
    notes += [error] if error else []
    return f"""<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
{'<meta http-equiv="refresh" content="10">' if waiting else ""}
<title>アプリの承認</title><style>{_CSS}</style></head><body><main>
<h1>アプリの承認 <span class="badge {badge[0]}">{badge[1]}</span></h1>
<dl><dt>アプリの ID</dt><dd>{escape(app_id)}</dd><dt>認証アプリ</dt><dd>{escape(issuer_url)}</dd></dl>
<section>{"".join(f'<p class="note" role="alert">{escape(n)}</p>' for n in notes)}{body}</section>
</main></body></html>"""


def _key(label: str, private_key: str) -> str:
    return f"<dl><dt>{label}</dt><dd>{AppKey.from_pem(private_key).thumbprint()}</dd></dl>"


_CSS = """
*{box-sizing:border-box;margin:0}
body{font:15px/1.7 system-ui,sans-serif;color:#0f172a;background:#f8fafc}
main{max-width:720px;margin:0 auto;padding:32px 20px;display:grid;gap:16px}
h1{font-size:22px;display:flex;align-items:center;gap:12px}
section{background:#fff;border:1px solid #e2e8f0;border-radius:8px;padding:20px;display:grid;gap:14px}
dl{display:grid;grid-template-columns:auto 1fr;gap:4px 18px;font-size:14px}
dt{color:#64748b}
dd{font-family:ui-monospace,monospace;font-size:13px;word-break:break-all;align-self:center}
.badge{font-size:13px;padding:1px 10px;border-radius:5px}
.gray{background:#e2e8f0;color:#334155}.amber{background:#fef3c7;color:#92400e}.green{background:#d1fae5;color:#065f46}
.hint{color:#64748b;font-size:13px}
.note{background:#fef2f2;color:#991b1b;border-radius:6px;padding:10px 12px;font-size:14px}
button,.button{display:inline-block;font:600 14px system-ui,sans-serif;background:#0284c7;color:#fff;border:1px solid #0284c7;border-radius:6px;padding:8px 14px;text-decoration:none;cursor:pointer}
button.secondary{background:#fff;color:#334155;border-color:#cbd5e1}
"""
