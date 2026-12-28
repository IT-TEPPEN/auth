import argparse
import json
import sys
from typing import List, Optional

from .approval import Approval
from .exceptions import AuthenticationServerException
from .key_status import KeyStatus
from .registered_app import registered_app

_NEXT = {
    KeyStatus.REQUESTED: "承認待ち：管理者が決めるのを待っています。",
    KeyStatus.REJECTED: "管理者が、申し込みを断りました。",
    KeyStatus.EXPIRED: "申し込みは、期限が切れました。",
}


def main(argv: Optional[List[str]] = None) -> int:
    """The approval of an app without a URL, whose owner pastes the key (the auth app's ADR-026 §8)."""
    parser = argparse.ArgumentParser(prog="python -m fastauth", description="URL のないアプリの承認")
    commands = parser.add_subparsers(dest="command", required=True)
    for name, text in (
        ("public-key", "次に承認してもらう公開鍵を出す。認証アプリの画面に貼る"),
        ("status", "承認されているかを認証アプリに聞く。承認されていれば 0、まだなら 1 で終わる"),
    ):
        commands.add_parser(name, help=text, description=text)
    args = parser.parse_args(argv)
    try:
        app = registered_app()
    except Exception as e:  # the settings, or the app's module that AUTH_KEY_STORE names
        parser.error(str(e))

    if args.command == "public-key":
        app.keys.make_next()
        key = app.keys.next()
        print(json.dumps(key.public_jwk()))
        print(f"\n鍵の指紋: {key.thumbprint()}", file=sys.stderr)
        print(f"{app.issuer_url}/apps/{app.app_id} の「承認」で、上の公開鍵を貼って申し込んでください。", file=sys.stderr)
        return 0

    try:
        approval = app.approval()
    except AuthenticationServerException as e:
        print(f"認証アプリに確かめられませんでした: {e}", file=sys.stderr)
        return 2
    app.keep(approval)
    print(_describe(approval))
    return 0 if approval.approved() is not None else 1


def _describe(approval: Approval) -> str:
    key = approval.approved()
    lines = ["承認前：承認された鍵がありません。" if key is None else f"承認済み：鍵の指紋 {key.thumbprint()}"]
    if approval.keys.next is not None and approval.next_status in _NEXT:
        lines.append(f"{_NEXT[approval.next_status]}（申し込んだ鍵の指紋 {approval.keys.next.thumbprint()}）")
    return "\n".join(lines)


if __name__ == "__main__":
    sys.exit(main())
