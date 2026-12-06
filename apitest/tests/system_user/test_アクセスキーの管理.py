import time
from datetime import datetime, timedelta, timezone

import pytest

from support.helpers import by_id, without_secret


def _keys_url(base_url_v2, sysuser_id):
    return f"{base_url_v2}/system-users/{sysuser_id}/access-keys"


# ---- 取得 -----------------------------------------------------------------


@pytest.mark.parametrize("viewer", ["admin", "user1"])
def test_正常系_管理者と所有者はアクセスキー一覧を取得可能(request, base_url_v2, sysuser1, viewer):
    session = request.getfixturevalue(viewer).session

    response = session.get(_keys_url(base_url_v2, sysuser1.id))

    assert response.status_code == 200
    assert by_id(response.json()) == by_id(
        [
            without_secret(sysuser1.key_active),
            without_secret(sysuser1.key_with_expiry),
        ]
    )


def test_正常系_期限切れのアクセスキーは一覧に含まれない(api, base_url_v2, user1, sysuser1):
    expired = api.create_access_key(user1, sysuser1.id, expires_in=1, expires_in_unit="second")
    time.sleep(2)

    response = user1.session.get(_keys_url(base_url_v2, sysuser1.id))

    assert response.status_code == 200
    assert expired["id"] not in by_id(response.json())


# ---- 作成 -----------------------------------------------------------------


@pytest.mark.parametrize("creator", ["admin", "user1"])
def test_正常系_管理者と所有者はアクセスキーを追加可能(
    request, base_url_v2, sysuser_without_keys, creator
):
    user = request.getfixturevalue(creator)
    url = _keys_url(base_url_v2, sysuser_without_keys["id"])

    response = user.session.post(url, json={"name": "test_access_key", "description": "desc"})

    assert response.status_code == 201
    created = response.json()
    assert created["access_key"].startswith("SYSUSER-ACCESS-KEY-")
    assert created == {
        "id": created["id"],
        "name": "test_access_key",
        "description": "desc",
        "is_active": True,
        "access_key": created["access_key"],
        "created_at": created["created_at"],
        "created_by": user.id,
        "expired_at": None,
    }

    listed = user.session.get(url)
    assert listed.status_code == 200
    assert listed.json() == [without_secret(created)]


def test_正常系_所有者は期限付きアクセスキーを追加可能(base_url_v2, user1, sysuser_without_keys):
    url = _keys_url(base_url_v2, sysuser_without_keys["id"])

    response = user1.session.post(
        url,
        json={"name": "k", "description": "d", "expires_in": 30, "expires_in_unit": "day"},
    )

    assert response.status_code == 201
    expired_at = response.json()["expired_at"]
    assert expired_at is not None
    expected = datetime.now(timezone.utc) + timedelta(days=30)
    assert abs(datetime.fromisoformat(expired_at) - expected) < timedelta(seconds=5)

    detail = user1.session.get(f"{url}/{response.json()['id']}")
    assert detail.status_code == 200
    assert detail.json()["expired_at"] == expired_at


def test_異常系_所有者以外はアクセスキーを追加できない(base_url_v2, user2, sysuser1):
    response = user2.session.post(
        _keys_url(base_url_v2, sysuser1.id), json={"name": "k", "description": "d"}
    )

    assert response.status_code == 403
    assert response.json() == {"detail": "[USU306] アクセスキーの作成は許可されていません。"}


def test_異常系_削除済みのシステムユーザーではアクセスキーを生成できない(
    base_url_v2, admin, deleted_sysuser
):
    response = admin.session.post(
        _keys_url(base_url_v2, deleted_sysuser["id"]), json={"name": "k", "description": "d"}
    )

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


# ---- 有効・無効の切り替え -------------------------------------------------

@pytest.mark.parametrize("actor", ["admin", "user1"])
def test_正常系_管理者と所有者はアクセスキーを無効化可能(request, base_url_v2, sysuser1, actor):
    session = request.getfixturevalue(actor).session
    url = f"{_keys_url(base_url_v2, sysuser1.id)}/{sysuser1.key_active['id']}"

    response = session.patch(url, json={"is_active": False})

    assert response.status_code == 200
    assert response.json()["is_active"] is False
    assert session.get(url).json() == {
        **without_secret(sysuser1.key_active),
        "is_active": False,
    }


@pytest.mark.parametrize("actor", ["admin", "user1"])
def test_正常系_管理者と所有者はアクセスキーを有効化可能(
    request, base_url_v2, sysuser1, inactive_key, actor
):
    session = request.getfixturevalue(actor).session
    url = f"{_keys_url(base_url_v2, sysuser1.id)}/{inactive_key['id']}"
    assert session.get(url).json()["is_active"] is False  # 前提: 無効になっている

    response = session.patch(url, json={"is_active": True})

    assert response.status_code == 200
    assert session.get(url).json() == {**without_secret(inactive_key), "is_active": True}


@pytest.mark.parametrize("new_state", [False, True])
def test_異常系_所有者以外はアクセスキーの有効無効を変更できない(
    base_url_v2, user2, sysuser1, new_state
):
    url = f"{_keys_url(base_url_v2, sysuser1.id)}/{sysuser1.key_active['id']}"

    response = user2.session.patch(url, json={"is_active": new_state})

    assert response.status_code == 403
    assert response.json() == {"detail": "[USU308] アクセスキーの更新は許可されていません。"}
    assert user2.session.get(url).json()["is_active"] is True


# ---- 削除 -----------------------------------------------------------------


@pytest.mark.parametrize("actor", ["admin", "user1"])
def test_正常系_管理者と所有者はアクセスキーを削除可能(request, base_url_v2, sysuser1, actor):
    session = request.getfixturevalue(actor).session
    url = _keys_url(base_url_v2, sysuser1.id)

    response = session.delete(f"{url}/{sysuser1.key_active['id']}")

    assert response.status_code == 204
    remaining = by_id(session.get(url).json())
    assert set(remaining) == {sysuser1.key_with_expiry["id"]}


def test_異常系_存在しないアクセスキーの削除(base_url_v2, user1, sysuser1):
    response = user1.session.delete(
        f"{_keys_url(base_url_v2, sysuser1.id)}/xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
    )

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU201] 指定されたIDのアクセスキーは存在しません。"}


def test_異常系_所有者以外はアクセスキーを削除できない(base_url_v2, user2, sysuser1):
    response = user2.session.delete(
        f"{_keys_url(base_url_v2, sysuser1.id)}/{sysuser1.key_active['id']}"
    )

    assert response.status_code == 403
    assert response.json() == {"detail": "[USU307] アクセスキーの削除は許可されていません。"}
