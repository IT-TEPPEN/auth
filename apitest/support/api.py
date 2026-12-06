"""テストデータを API 経由で準備するための補助関数。

DB に直接書き込まないことで、テストが実装の内部構造（テーブル定義や
パスワードの保存方式）に依存しないようにしている。
"""

from __future__ import annotations

import uuid
from dataclasses import dataclass, field

import requests

from .mailbox import Mailbox

SUBJECT_NEW_USER = "ユーザー作成のお知らせ"
SUBJECT_RESET_PASSWORD = "パスワード再設定"


@dataclass
class TestUser:
    __test__ = False  # pytest にテストクラスとして扱わせない

    id: int
    email: str
    password: str
    is_admin: bool
    session: requests.Session = field(repr=False)


def unique(prefix: str) -> str:
    return f"{prefix}-{uuid.uuid4().hex[:12]}"


def new_employee_num() -> str:
    """他のテストと重ならない11桁の社員番号。"""
    return str(uuid.uuid4().int)[:11]


class AuthApi:
    def __init__(self, base_url: str, mailbox: Mailbox):
        self.base_url = base_url  # 例: http://127.0.0.1:12345/api
        self.mailbox = mailbox

    # ---- 認証 -------------------------------------------------------------

    def sign_in(self, email: str, password: str) -> TestUser:
        session = requests.Session()
        res = session.post(
            f"{self.base_url}/auth/sign-in",
            json={"email": email, "password": password},
        )
        assert res.status_code == 201, f"サインインに失敗: {res.status_code} {res.text}"

        me = session.get(f"{self.base_url}/auth/sign-in")
        assert me.status_code == 200, me.text
        payload = me.json()
        return TestUser(
            id=payload["id"],
            email=email,
            password=password,
            is_admin=bool(payload.get("is_admin")),
            session=session,
        )

    # ---- ユーザー ---------------------------------------------------------

    def create_user(
        self,
        admin: TestUser,
        *,
        email: str | None = None,
        employee_num: str | None = None,
        last_name: str = "試験",
        first_name: str = "太郎",
        phs_number: str | None = None,
    ) -> dict:
        """管理者としてユーザーを作成する（パスワードは未設定のまま）。"""
        res = admin.session.post(
            f"{self.base_url}/auth/users",
            json={
                "email": email or f"{unique('user')}@example.com",
                "employee_num": employee_num or new_employee_num(),
                "last_name": last_name,
                "first_name": first_name,
                "phs_number": phs_number,
            },
        )
        assert res.status_code == 201, f"ユーザー作成に失敗: {res.status_code} {res.text}"
        return res.json()

    def set_password_by_reset_mail(self, email: str, password: str) -> None:
        """パスワード再設定メールのリンクを使ってパスワードを設定する。"""
        before = len(
            [m for m in self.mailbox.messages_to(email) if SUBJECT_RESET_PASSWORD in m.subject]
        )
        res = requests.post(
            f"{self.base_url}/auth/reset-password-send-url", json={"email": email}
        )
        assert res.status_code == 201, res.text

        mail = self.mailbox.wait_for(email, SUBJECT_RESET_PASSWORD, count=before + 1)
        self.reset_password_with_code(mail.link_code(), password)

    def reset_password_with_code(self, code: str, password: str) -> None:
        session = requests.Session()
        res = session.get(f"{self.base_url}/auth/validate-code", params={"code": code})
        assert res.status_code == 200, f"コードの確認に失敗: {res.status_code} {res.text}"

        res = session.post(f"{self.base_url}/auth/reset-password", json={"password": password})
        assert res.status_code == 201, f"パスワード設定に失敗: {res.status_code} {res.text}"

    def new_user(self, admin: TestUser, **kwargs) -> TestUser:
        """ユーザーを作成し、パスワードを設定してサインインした状態で返す。"""
        created = self.create_user(admin, **kwargs)
        password = unique("pw")
        self.set_password_by_reset_mail(created["email"], password)
        user = self.sign_in(created["email"], password)
        assert user.id == created["user_id"]
        return user

    def sign_up(self, email: str | None = None, password: str = "signup-password"):
        """サインアップする。ユーザー情報（氏名など）は未登録の状態になる。"""
        email = email or f"{unique('signup')}@example.com"
        session = requests.Session()
        res = session.post(
            f"{self.base_url}/auth/sign-up", json={"email": email, "password": password}
        )
        assert res.status_code == 201, res.text
        return session, res.json()

    # ---- 組織・サイト -----------------------------------------------------

    def create_organization(self, admin: TestUser, name: str | None = None, parent: int | None = None) -> dict:
        body = {"name": name or unique("org")}
        if parent is not None:
            body["parent"] = parent
        res = admin.session.post(f"{self.base_url}/organizations", json=body)
        assert res.status_code == 201, res.text
        return res.json()

    def assign_member(self, admin: TestUser, organization_id: int, user_id: int) -> dict:
        res = admin.session.post(
            f"{self.base_url}/organizations/{organization_id}/members", json={"user_id": user_id}
        )
        assert res.status_code == 201, res.text
        return res.json()

    def create_site(self, admin: TestUser, url: str | None = None) -> dict:
        res = admin.session.post(
            f"{self.base_url}/sites", json={"url": url or f"https://{unique('site')}.example.com"}
        )
        assert res.status_code == 201, res.text
        return res.json()

    # ---- システムユーザー -------------------------------------------------

    def create_system_user(
        self,
        owner: TestUser,
        *,
        username: str | None = None,
        application_urls: list[str] | None = None,
    ) -> dict:
        res = owner.session.post(
            f"{self.base_url}/v2/system-users",
            json={
                "username": username or unique("sysuser"),
                "application_urls": application_urls or [],
            },
        )
        assert res.status_code == 201, res.text
        return res.json()

    def create_access_key(
        self,
        owner: TestUser,
        system_user_id: str,
        *,
        name: str | None = None,
        description: str | None = None,
        expires_in: int | None = None,
        expires_in_unit: str | None = None,
    ) -> dict:
        res = owner.session.post(
            f"{self.base_url}/v2/system-users/{system_user_id}/access-keys",
            json={
                "name": name or unique("key"),
                "description": description,
                "expires_in": expires_in,
                "expires_in_unit": expires_in_unit,
            },
        )
        assert res.status_code == 201, res.text
        return res.json()
