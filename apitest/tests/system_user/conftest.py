from dataclasses import dataclass

import pytest

from support.helpers import URL_1, URL_2


@dataclass
class PreparedSystemUser:
    id: str
    username: str
    owner_id: int
    application_urls: list[str]
    key_active: dict  # 有効・期限なし（作成時のレスポンス。access_key を含む）
    key_with_expiry: dict  # 有効・遠い将来に期限切れ


@pytest.fixture
def sysuser1(api, user1) -> PreparedSystemUser:
    """user1 が所有し、アプリケーションURLとアクセスキー2本を持つシステムユーザー。"""
    su = api.create_system_user(user1, application_urls=[URL_1, URL_2])
    key_active = api.create_access_key(user1, su["id"])
    key_with_expiry = api.create_access_key(
        user1, su["id"], expires_in=100, expires_in_unit="year"
    )

    return PreparedSystemUser(
        id=su["id"],
        username=su["username"],
        owner_id=user1.id,
        application_urls=[URL_1, URL_2],
        key_active=key_active,
        key_with_expiry=key_with_expiry,
    )


@pytest.fixture
def inactive_key(api, base_url_v2, user1, sysuser1) -> dict:
    """sysuser1 に追加して無効化したアクセスキー。"""
    key = api.create_access_key(user1, sysuser1.id)
    res = user1.session.patch(
        f"{base_url_v2}/system-users/{sysuser1.id}/access-keys/{key['id']}",
        json={"is_active": False},
    )
    assert res.status_code == 200, res.text
    return {**key, "is_active": False}


@pytest.fixture
def sysuser_without_keys(api, user1) -> dict:
    """user1 が所有する、アクセスキーを持たないシステムユーザー。"""
    return api.create_system_user(user1)


@pytest.fixture
def deleted_sysuser(api, base_url_v2, user1) -> dict:
    su = api.create_system_user(user1)
    res = user1.session.delete(f"{base_url_v2}/system-users/{su['id']}")
    assert res.status_code == 204, res.text
    return su

