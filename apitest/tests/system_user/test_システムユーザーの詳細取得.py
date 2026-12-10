import pytest

from support.helpers import by_id, without_secret


@pytest.mark.parametrize("viewer", ["admin", "user1"])
def test_正常系_管理者と所有者は詳細を取得できる(request, base_url_v2, sysuser1, viewer):
    session = request.getfixturevalue(viewer).session

    response = session.get(f"{base_url_v2}/system-users/{sysuser1.id}")

    assert response.status_code == 200
    data = response.json()
    assert data["username"] == sysuser1.username
    assert data["owner_id"] == sysuser1.owner_id
    assert data["is_active"] is True
    assert data["applications"] == []
    assert set(data["application_urls"]) == set(sysuser1.application_urls)
    assert data["created_at"] is not None
    assert data["updated_at"] is not None
    assert data["deleted_at"] is None
    # 一覧・詳細ではアクセスキーの値そのもの（access_key）は返さない
    assert by_id(data["access_keys"]) == by_id(
        [
            without_secret(sysuser1.key_active),
            without_secret(sysuser1.key_with_expiry),
        ]
    )


def test_異常系_存在しないシステムユーザーの詳細取得(base_url_v2, admin):
    response = admin.session.get(f"{base_url_v2}/system-users/sysuser-99999999")

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


def test_仕様確認_所有者以外の一般ユーザーも詳細を参照できる(base_url_v2, user2, sysuser1):
    """現状の実装の動きを記録するテスト。意図した仕様かは要確認。"""
    response = user2.session.get(f"{base_url_v2}/system-users/{sysuser1.id}")

    assert response.status_code == 200
    assert all("access_key" not in key for key in response.json()["access_keys"])


def test_異常系_未サインインでは詳細を取得できない(base_url_v2, anonymous, sysuser1):
    response = anonymous.get(f"{base_url_v2}/system-users/{sysuser1.id}")

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


def test_正常系_削除済みのシステムユーザーも詳細は返す(base_url_v2, user1, deleted_sysuser):
    response = user1.session.get(f"{base_url_v2}/system-users/{deleted_sysuser['id']}")

    assert response.status_code == 200
    assert response.json()["deleted_at"] is not None
    assert response.json()["is_active"] is False
