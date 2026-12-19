"""/api/v3（グループ・秘密の項目・アプリ）を、コンテキストをまたぐ操作と同時の操作で崩せないかを確かめる。

秘密の保管は既定で止まっているので、このディレクトリだけ SECRETS_ENABLED で出したスタックを使う。
"""

from __future__ import annotations

import pytest

from support.api import TestUser, unique
from support.stack import AuthStack, StackSettings


@pytest.fixture(scope="session")
def stack():
    s = AuthStack(StackSettings(secrets_enabled=True)).start()
    yield s
    s.stop()


@pytest.fixture(scope="session")
def v3(stack) -> "V3":
    return V3(f"{stack.api_url}/api/v3", f"{stack.api_url}/api")


class V3:
    """テストデータを作る補助。応答の確かめは各テストで行う。"""

    def __init__(self, base: str, legacy: str):
        self.base = base
        self.legacy = legacy

    # ---- グループ ----------------------------------------------------------

    def create_group(self, user: TestUser) -> dict:
        res = user.session.post(f"{self.base}/groups", json={"name": unique("group")})
        assert res.status_code == 201, res.text
        return res.json()

    def group(self, user: TestUser, group_id: str) -> dict:
        res = user.session.get(f"{self.base}/groups/{group_id}")
        assert res.status_code == 200, res.text
        return res.json()

    def add_member(self, actor: TestUser, group_id: str, account_id: int):
        return actor.session.post(f"{self.base}/groups/{group_id}/members", json={"account_id": account_id})

    def add_manager(self, actor: TestUser, group_id: str, account_id: int):
        return actor.session.post(f"{self.base}/groups/{group_id}/managers", json={"account_id": account_id})

    def remove_manager(self, actor: TestUser, group_id: str, account_id: int):
        return actor.session.delete(f"{self.base}/groups/{group_id}/managers/{account_id}")

    def add_system_user(self, actor: TestUser, group_id: str, system_user_id: str):
        return actor.session.post(f"{self.base}/groups/{group_id}/system-users", json={"system_user_id": system_user_id})

    def delete_group(self, actor: TestUser, group_id: str):
        return actor.session.delete(f"{self.base}/groups/{group_id}")

    # ---- 秘密の項目 --------------------------------------------------------

    def register_secret(self, actor: TestUser, group_id: str, name: str | None = None, usage: str = "system"):
        return actor.session.post(
            f"{self.base}/secrets",
            json={
                "group_id": group_id,
                "kind": "generic",
                "name": name or unique("secret"),
                "usage": usage,
                "secrets": {"token": "s3cr3t"},
            },
        )

    def secrets_of(self, admin: TestUser, group_id: str) -> list[dict]:
        res = admin.session.get(f"{self.base}/secrets", params={"group_id": group_id})
        assert res.status_code == 200, res.text
        return res.json()["items"]

    # ---- アプリ -------------------------------------------------------------

    def create_app(self, user: TestUser) -> dict:
        res = user.session.post(f"{self.base}/apps", json={"name": unique("app")})
        assert res.status_code == 201, res.text
        return res.json()

    # ---- ユーザーの状態（/api の管理者の操作） ------------------------------

    def deactivate(self, admin: TestUser, user_id: int, force: bool = False):
        params = {"force": "1"} if force else {}
        return admin.session.patch(f"{self.legacy}/users/{user_id}/active/0", params=params)

    def delete_user(self, admin: TestUser, user_id: int, force: bool = False):
        params = {"force": "1"} if force else {}
        return admin.session.delete(f"{self.legacy}/users/{user_id}", params=params)
