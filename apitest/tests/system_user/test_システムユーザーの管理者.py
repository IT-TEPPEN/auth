"""システムユーザーの管理者（ADR-013 の 5、1.2.0 から）。変更できるのは、管理者権限を持つユーザーか、そのシステムユーザーの管理者。"""

import pytest

MSG_NOT_ALLOWED = "[USU309] システムユーザの更新は許可されていません。"


def _managers_url(base_url_v2, sysuser_id):
    return f"{base_url_v2}/system-users/{sysuser_id}/managers"


def _add(session, base_url_v2, sysuser_id, user_id):
    return session.post(_managers_url(base_url_v2, sysuser_id), json={"user_id": user_id})


def _remove(session, base_url_v2, sysuser_id, user_id):
    return session.delete(f"{_managers_url(base_url_v2, sysuser_id)}/{user_id}")


def test_正常系_作った人が最初の管理者になる(base_url_v2, user1, sysuser_without_keys):
    detail = user1.session.get(f"{base_url_v2}/system-users/{sysuser_without_keys['id']}").json()

    assert sysuser_without_keys["manager_ids"] == [user1.id]
    assert detail["manager_ids"] == [user1.id]


@pytest.mark.parametrize("actor", ["admin", "user1"])
def test_正常系_管理者権限を持つユーザーとシステムユーザーの管理者は管理者を足せる(
    request, base_url_v2, user1, user2, sysuser_without_keys, actor
):
    session = request.getfixturevalue(actor).session

    response = _add(session, base_url_v2, sysuser_without_keys["id"], user2.id)

    assert response.status_code == 200
    assert sorted(response.json()["manager_ids"]) == sorted([user1.id, user2.id])


def test_正常系_同じユーザーを足しても変わらない(base_url_v2, user1, user2, sysuser_without_keys):
    _add(user1.session, base_url_v2, sysuser_without_keys["id"], user2.id)

    response = _add(user1.session, base_url_v2, sysuser_without_keys["id"], user2.id)

    assert response.status_code == 200
    assert sorted(response.json()["manager_ids"]) == sorted([user1.id, user2.id])


def test_正常系_足された管理者はシステムユーザーを変更できる(base_url_v2, user1, user2, sysuser_without_keys):
    su_id = sysuser_without_keys["id"]
    _add(user1.session, base_url_v2, su_id, user2.id)

    renamed = user2.session.patch(f"{base_url_v2}/system-users/{su_id}", json={"username": f"{su_id}-renamed"})
    key = user2.session.post(f"{base_url_v2}/system-users/{su_id}/access-keys", json={"name": "k"})

    assert renamed.status_code == 200
    assert key.status_code == 201


def test_正常系_管理者から外れた作成者はシステムユーザーを変更できない(base_url_v2, user1, user2, sysuser_without_keys):
    su_id = sysuser_without_keys["id"]
    _add(user1.session, base_url_v2, su_id, user2.id)

    response = _remove(user2.session, base_url_v2, su_id, user1.id)

    assert response.status_code == 200
    assert response.json()["manager_ids"] == [user2.id]
    assert response.json()["owner_id"] == user1.id  # 作った人は記録として残る
    renamed = user1.session.patch(f"{base_url_v2}/system-users/{su_id}", json={"username": f"{su_id}-renamed"})
    assert renamed.status_code == 403
    assert renamed.json() == {"detail": MSG_NOT_ALLOWED}


def test_異常系_管理者でない一般ユーザーは管理者を足せも外せもしない(base_url_v2, user1, user2, new_user, sysuser_without_keys):
    su_id = sysuser_without_keys["id"]
    _add(user1.session, base_url_v2, su_id, user2.id)
    stranger = new_user()

    for response in [
        _add(stranger.session, base_url_v2, su_id, stranger.id),
        _remove(stranger.session, base_url_v2, su_id, user2.id),
    ]:
        assert response.status_code == 403
        assert response.json() == {"detail": MSG_NOT_ALLOWED}


def test_異常系_最後の管理者は外せない(base_url_v2, user1, sysuser_without_keys):
    response = _remove(user1.session, base_url_v2, sysuser_without_keys["id"], user1.id)

    assert response.status_code == 400
    assert response.json() == {"detail": "[USU007] 最後の管理者は外せません。"}


def test_異常系_有効な管理者がいなくなるなら外せない(base_url, base_url_v2, admin, user1, user2, sysuser_without_keys):
    su_id = sysuser_without_keys["id"]
    _add(user1.session, base_url_v2, su_id, user2.id)
    assert admin.session.patch(f"{base_url}/users/{user2.id}/active/0").status_code == 200

    response = _remove(user1.session, base_url_v2, su_id, user1.id)

    assert response.status_code == 400
    assert response.json() == {"detail": "[USU008] 有効な管理者がいなくなるため外せません。"}


@pytest.mark.parametrize("state", ["deactivated", "missing"])
def test_異常系_無効なユーザーや存在しないユーザーは足せない(base_url, base_url_v2, admin, user1, user2, sysuser_without_keys, state):
    if state == "deactivated":
        admin.session.patch(f"{base_url}/users/{user2.id}/active/0")
    user_id = user2.id if state == "deactivated" else 99999999

    response = _add(user1.session, base_url_v2, sysuser_without_keys["id"], user_id)

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU005] 管理者に追加するユーザが存在しないか、無効です。"}


def test_異常系_管理者でないユーザーは外せない(base_url_v2, admin, user1, sysuser_without_keys):
    response = _remove(user1.session, base_url_v2, sysuser_without_keys["id"], admin.id)

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU006] 指定されたユーザはシステムユーザの管理者ではありません。"}


@pytest.mark.parametrize("method", ["add", "remove"])
def test_異常系_存在しないシステムユーザーの管理者は変えられない(base_url_v2, admin, user1, method):
    action = _add if method == "add" else _remove

    response = action(admin.session, base_url_v2, "sysuser-99999999", user1.id)

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


@pytest.mark.parametrize("method", ["add", "remove"])
def test_異常系_未サインインでは管理者を変えられない(base_url_v2, anonymous, user1, sysuser_without_keys, method):
    action = _add if method == "add" else _remove

    response = action(anonymous, base_url_v2, sysuser_without_keys["id"], user1.id)

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


def test_異常系_user_idが整数でないと422(base_url_v2, user1, sysuser_without_keys):
    response = _add(user1.session, base_url_v2, sysuser_without_keys["id"], "x")

    assert response.status_code == 422
    assert response.json()["detail"][0]["type"] == "int_parsing"
    assert response.json()["detail"][0]["loc"] == ["body", "user_id"]
