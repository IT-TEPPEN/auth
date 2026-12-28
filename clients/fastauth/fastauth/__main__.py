import argparse
import importlib
import json
import sys
from typing import List, Optional

from .app_keys import AppKeyRepository
from .approval import Approval, get_approval
from .env import AUTH_APP_ID, AUTH_ISSUER_URL
from .exceptions import AuthenticationServerException, RefusedByAuthAppException
from .key_status import KeyStatus
from .key_store import KeyStore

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
        command = commands.add_parser(name, help=text, description=text)
        command.add_argument(
            "key_store", type=_key_store, metavar="モジュール:変数", help="アプリが使う KeyStore。例：batch.keys:key_store"
        )
    args = parser.parse_args(argv)
    if AUTH_APP_ID is None or AUTH_ISSUER_URL is None:
        parser.error("環境変数 AUTH_ISSUER_URL と AUTH_APP_ID が必要です。")
    repository = AppKeyRepository(AUTH_APP_ID, args.key_store)

    if args.command == "public-key":
        repository.make_next()
        key = repository.next()
        print(json.dumps(key.public_jwk()))
        print(f"\n鍵の指紋: {key.thumbprint()}", file=sys.stderr)
        print(f"{AUTH_ISSUER_URL}/apps/{AUTH_APP_ID} の「承認」で、上の公開鍵を貼って申し込んでください。", file=sys.stderr)
        return 0

    try:
        approval = get_approval(repository.find(), AUTH_APP_ID, AUTH_ISSUER_URL)
    except (AuthenticationServerException, RefusedByAuthAppException) as e:
        print(f"認証アプリに確かめられませんでした: {e}", file=sys.stderr)
        return 2
    newly_approved = approval.newly_approved()
    if newly_approved is not None:
        repository.approve_next(newly_approved)
    print(_describe(approval))
    return 0 if approval.approved() is not None else 1


def _describe(approval: Approval) -> str:
    key = approval.approved()
    lines = ["承認前：承認された鍵がありません。" if key is None else f"承認済み：鍵の指紋 {key.thumbprint()}"]
    if approval.keys.next is not None and approval.next_status in _NEXT:
        lines.append(f"{_NEXT[approval.next_status]}（申し込んだ鍵の指紋 {approval.keys.next.thumbprint()}）")
    return "\n".join(lines)


def _key_store(target: str) -> KeyStore:
    module, _, variable = target.partition(":")
    if not module or not variable:
        raise argparse.ArgumentTypeError(f"「モジュール:変数」の形にしてください: {target}")
    try:
        found = getattr(importlib.import_module(module), variable)
    except (ImportError, AttributeError) as e:
        raise argparse.ArgumentTypeError(f"読み込めません: {e}") from e
    if not isinstance(found, KeyStore):
        raise argparse.ArgumentTypeError(f"KeyStore ではありません: {target}")
    return found


if __name__ == "__main__":
    sys.exit(main())
