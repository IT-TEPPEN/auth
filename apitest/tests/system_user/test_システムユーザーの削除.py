def _owned_ids(session, base_url_v2, owner_id):
    res = session.get(f"{base_url_v2}/system-users", params={"owner_id": owner_id})
    assert res.status_code == 200
    return {d["id"] for d in res.json()["system_users"]}


def test_正常系_管理者が削除可能(base_url_v2, admin, user1, sysuser_without_keys):
    response = admin.session.delete(f"{base_url_v2}/system-users/{sysuser_without_keys['id']}")

    assert response.status_code == 204
    assert sysuser_without_keys["id"] not in _owned_ids(admin.session, base_url_v2, user1.id)


def test_正常系_一般ユーザーは自身が作成したシステムユーザーを削除可能(
    base_url_v2, user1, sysuser_without_keys
):
    response = user1.session.delete(f"{base_url_v2}/system-users/{sysuser_without_keys['id']}")

    assert response.status_code == 204
    assert sysuser_without_keys["id"] not in _owned_ids(user1.session, base_url_v2, user1.id)


def test_異常系_存在しないシステムユーザを削除(base_url_v2, admin):
    response = admin.session.delete(f"{base_url_v2}/system-users/sysuser-99999999")

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


def test_異常系_管理者以外のユーザは他のユーザが作成したシステムユーザを削除できない(
    base_url_v2, user2, sysuser_without_keys
):
    response = user2.session.delete(f"{base_url_v2}/system-users/{sysuser_without_keys['id']}")

    assert response.status_code == 403
    assert response.json() == {"detail": "[USU305] システムユーザの削除は許可されていません。"}


def test_異常系_アクセスキーを持つシステムユーザは削除できない(base_url_v2, admin, sysuser1):
    response = admin.session.delete(f"{base_url_v2}/system-users/{sysuser1.id}")

    assert response.status_code == 400
    assert response.json() == {
        "detail": "[USU202] アクセスキーを持つシステムユーザは削除できません。"
    }


def test_異常系_削除済みのシステムユーザーは削除できない(base_url_v2, user1, deleted_sysuser):
    response = user1.session.delete(f"{base_url_v2}/system-users/{deleted_sysuser['id']}")

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


def test_異常系_未サインインでは削除できない(base_url_v2, anonymous, sysuser_without_keys):
    response = anonymous.delete(f"{base_url_v2}/system-users/{sysuser_without_keys['id']}")

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}
