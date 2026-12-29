import json
import logging
from dataclasses import dataclass
from html import escape
from typing import Tuple

from .app_key import AppKey
from .approval import Approval
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .key_status import KeyStatus
from .registered_app import RegisteredApp
from .web import Route, WebAnswer, WebRequest

_logger = logging.getLogger("teppen_auth")


@dataclass(frozen=True)
class _Section:
    color: str
    badge: str
    body: str
    reloads: bool


_ENDED = {
    KeyStatus.REJECTED: "管理者が、前の申し込みを断りました。",
    KeyStatus.EXPIRED: "前の申し込みは、期限が切れました。",
}


class SetupPage:
    """/auth-setup, which shows whether the app is approved, and /auth-setup/jwks.json, from which the
    auth app takes the key when an owner requests the approval.

    They need no sign-in: they give only what is public, and no visit changes a key that is
    requested or approved.
    """

    def __init__(self, app: RegisteredApp):
        self._app = app

    def routes(self) -> Tuple[Route, ...]:
        """What the framework serves, right under the app's URL."""
        return (Route("GET", "/auth-setup", self._show), Route("GET", "/auth-setup/jwks.json", self._publish_next_key))

    def _publish_next_key(self, _: WebRequest) -> WebAnswer:
        self._app.keys.make_next()
        return WebAnswer(
            200,
            (("Content-Type", "application/jwk-set+json"), ("Cache-Control", "no-store")),
            json.dumps({"keys": [self._app.keys.next().public_jwk()]}),
        )

    def _show(self, _: WebRequest) -> WebAnswer:
        app = self._app
        try:
            approval = app.approval()
            app.keep(approval)
            section = _section(app.app_id, app.issuer_url, approval)
        except AuthenticationServerException as e:
            section = _Section("gray", "確かめられません", _note(_explain(e)), reloads=True)
        return WebAnswer(
            200,
            (
                ("Content-Type", "text/html; charset=utf-8"),
                ("Cache-Control", "no-store"),
                (
                    "Content-Security-Policy",
                    "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'",
                ),
            ),
            _page(app.app_id, app.issuer_url, section),
        )


def _explain(e: Exception) -> str:
    _logger.warning("the auth app did not answer about the approval", exc_info=e)
    if isinstance(e, RefusedByAuthAppException):
        return f"認証アプリに断られました。AUTH_APP_ID・AUTH_ISSUER_URL と、サーバーの時刻を確かめてください。（{e}）"
    return "認証アプリにつながりませんでした。認証アプリの URL の設定と、このアプリのサーバーから認証アプリにつながるかを確かめてください。"


def _section(app_id: str, issuer_url: str, approval: Approval) -> _Section:
    keys, next_status, approved = approval.keys, approval.next_status, approval.approved()
    notes = _note(_ENDED[next_status]) if next_status in _ENDED else ""
    open_app = f'<p><a class="button" href="{escape(f"{issuer_url}/apps/{app_id}")}" target="_blank" rel="noreferrer">認証アプリの画面を開く</a></p>'
    if approved is not None:
        body = f"""{notes}
<p>管理者がこのアプリを承認しました。することはありません。</p>
{_key("鍵の指紋", approved)}"""
        if keys.next is not None and next_status == KeyStatus.REQUESTED:
            body += f"""
<p>新しい鍵への入れ替えを、管理者が決めるのを待っています。承認されるまで、いまの鍵を使います。</p>
{_key("新しい鍵の指紋", keys.next)}"""
        body += '<p class="hint">鍵を入れ替えるときは、認証アプリの画面で「鍵を入れ替える」を押します。</p>'
        return _Section("green", "承認済み", body, reloads=next_status == KeyStatus.REQUESTED)
    if keys.next is not None and next_status == KeyStatus.REQUESTED:
        return _Section("amber", "承認待ち", f"""
<p>管理者が決めるのを待っています。決まると、この画面は自動で変わります。</p>
{_key("申し込んだ鍵の指紋", keys.next)}
{open_app}""", reloads=True)
    if keys.approved is not None:
        notes += _note("前に承認された鍵は、使えなくなっています。管理者が承認を外したか、別の鍵に入れ替わりました。")
    return _Section("gray", "承認前", f"""{notes}
<p>このアプリが認証アプリの API を呼ぶには、管理者の承認が要ります。アプリの持ち主が、認証アプリの画面で申し込んでください。</p>
<ol><li>「アプリの URL」に、このアプリの URL を登録する</li><li>「承認」で、リポジトリの URL を入れて申し込む</li></ol>
{open_app}
<p class="hint">鍵は、申し込むと認証アプリがこのアプリから取ります。作ったり貼ったりする必要はありません。</p>
<p class="hint">認証アプリの画面で承認待ちか承認済みなのに、ここが「承認前」のままなら、このアプリは申し込んだ鍵を持っていません。鍵の置き場を確かめて、申し込み直してください。</p>""", reloads=True)


def _page(app_id: str, issuer_url: str, section: _Section) -> str:
    return f"""<!DOCTYPE html>
<html lang="ja"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
{'<meta http-equiv="refresh" content="10">' if section.reloads else ""}
<title>アプリの承認</title><style>{_CSS}</style></head><body><main>
<h1>アプリの承認 <span class="badge {section.color}">{section.badge}</span></h1>
<dl><dt>アプリの ID</dt><dd>{escape(app_id)}</dd><dt>認証アプリ</dt><dd>{escape(issuer_url)}</dd></dl>
<section>{section.body}</section>
</main></body></html>"""


def _note(text: str) -> str:
    return f'<p class="note" role="alert">{escape(text)}</p>'


def _key(label: str, key: AppKey) -> str:
    return f"<dl><dt>{label}</dt><dd>{key.thumbprint()}</dd></dl>"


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
.button{display:inline-block;justify-self:start;font:600 14px system-ui,sans-serif;background:#0284c7;color:#fff;border:1px solid #0284c7;border-radius:6px;padding:8px 14px;text-decoration:none}
ol{padding-left:1.4em}
"""
