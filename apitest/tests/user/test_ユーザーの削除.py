"""DELETE /api/users/{id}: 管理者がユーザーを論理削除する（ADR-013、1.2.0 から）。"""

import pytest
import requests

from support.api import new_employee_num
from support.helpers import original_user_fields

MSG_SOLE_MANAGER = "[UAU020] このユーザだけが管理するシステムユーザがあります。"


def _delete(session, base_url, user_id, **params):
    return session.delete(f"{base_url}/users/{user_id}", params=params)


def test_正常系_管理者はユーザーを削除でき詳細は状態つきで残る(base_url, admin, user1):
    before = requests.get(f"{base_url}/users/{user1.id}").json()

    response = _delete(admin.session, base_url, user1.id)

    assert response.status_code == 200
    assert response.json()["status"] == "deleted"
    assert original_user_fields(response.json()) == original_user_fields(before)
    detail = requests.get(f"{base_url}/users/{user1.id}")
    assert detail.status_code == 200
    assert detail.json()["status"] == "deleted"


def test_正常系_削除したユーザーは一覧から外れstatus指定で出る(base_url, admin, user1, user2):
    _delete(admin.session, base_url, user1.id)
    ids = [user1.id, user2.id]

    listed = requests.get(f"{base_url}/users", params={"user_id": ids}).json()
    deleted = requests.get(f"{base_url}/users", params={"user_id": ids, "status": "deleted"}).json()

    assert [u["id"] for u in listed] == [user2.id]
    assert [u["id"] for u in deleted] == [user1.id]


def test_正常系_削除したユーザーはサインインもリフレッシュもできない(base_url, admin, user1):
    issued = user1.session.post(f"{base_url}/tokens", json={"usecase": "app1"}).json()
    _delete(admin.session, base_url, user1.id)

    sign_in = requests.post(f"{base_url}/auth/sign-in", json={"email": user1.email, "password": user1.password})
    refresh = user1.session.post(f"{base_url}/auth/refresh")
    app_refresh = requests.post(
        f"{base_url}/tokens/refresh",
        json={"usecase": "app1"},
        headers={"Authorization": f"Bearer {issued['refresh_token']}"},
    )

    assert sign_in.status_code == 400
    assert sign_in.json() == {"detail": "[UAU007] メールアドレスもしくはパスワードが間違っています。"}
    assert refresh.status_code == 401
    assert app_refresh.status_code == 401


def test_正常系_削除したユーザーと同じメールアドレスと社員番号で作り直せる(api, base_url, admin):
    employee_num = new_employee_num()
    old = api.new_user(admin, employee_num=employee_num)
    _delete(admin.session, base_url, old.id)

    created = api.create_user(admin, email=old.email, employee_num=employee_num)

    assert created["user_id"] != old.id
    assert requests.get(f"{base_url}/users/{old.id}").json()["status"] == "deleted"


def test_正常系_削除を繰り返しても変わらない(base_url, admin, user1):
    _delete(admin.session, base_url, user1.id)

    response = _delete(admin.session, base_url, user1.id)

    assert response.status_code == 200
    assert response.json()["status"] == "deleted"


@pytest.mark.parametrize("path", ["active/1", "active/0", "admin/1"])
def test_異常系_削除したユーザーは変更できない(base_url, admin, user1, path):
    _delete(admin.session, base_url, user1.id)

    response = admin.session.patch(f"{base_url}/users/{user1.id}/{path}")

    assert response.status_code == 400
    assert response.json() == {"detail": "[UAU023] 削除されたユーザは変更できません。"}


def test_異常系_一般ユーザーは削除できない(base_url, user1, user2):
    response = _delete(user1.session, base_url, user2.id)

    assert response.status_code == 403
    assert response.json() == {"detail": "[UAU108] ユーザの削除権限がありません。"}


def test_異常系_自分自身は削除できない(base_url, admin):
    response = _delete(admin.session, base_url, admin.id)

    assert response.status_code == 400
    assert response.json() == {"detail": "[UAU021] 自身を削除することはできません。"}


def test_異常系_起動時の管理者はほかの管理者でも削除できない(api, base_url, admin, user1):
    admin.session.patch(f"{base_url}/users/{user1.id}/admin/1")
    other_admin = api.sign_in(user1.email, user1.password)

    response = _delete(other_admin.session, base_url, admin.id)

    assert response.status_code == 400
    assert response.json() == {"detail": "[UAU022] 起動時の管理者は削除できません。"}


def test_異常系_存在しないユーザーは削除できない(base_url, admin):
    response = _delete(admin.session, base_url, 987654321)

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU013] 指定されたユーザは存在しません。"}


def test_異常系_未サインインでは削除できない(base_url, anonymous, user1):
    response = _delete(anonymous, base_url, user1.id)

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


# ---- システムユーザーの管理者を削除するとき（ADR-013 の 6） -------------------


def test_異常系_ただ一人の管理者であるシステムユーザーがあると削除できない(api, base_url, base_url_v2, admin, user1):
    su = api.create_system_user(user1)

    response = _delete(admin.session, base_url, user1.id)

    assert response.status_code == 409
    assert response.json() == {
        "detail": MSG_SOLE_MANAGER,
        "system_users": [{"id": su["id"], "username": su["username"]}],
    }
    assert requests.get(f"{base_url}/users/{user1.id}").json()["status"] == "active"


def test_異常系_止めたシステムユーザーでも管理者がいなくなるなら削除できない(api, base_url, base_url_v2, admin, user1):
    su = api.create_system_user(user1)
    user1.session.patch(f"{base_url_v2}/system-users/{su['id']}/active/0")

    response = _delete(admin.session, base_url, user1.id)

    assert response.status_code == 409
    assert response.json()["system_users"] == [{"id": su["id"], "username": su["username"]}]


def test_正常系_強制で削除するとシステムユーザーもアクセスキーごと削除される(api, base_url, base_url_v2, admin, user1):
    su = api.create_system_user(user1, application_urls=["https://app.example.com"])
    key = api.create_access_key(user1, su["id"])

    response = _delete(admin.session, base_url, user1.id, force="1")

    assert response.status_code == 200
    detail = admin.session.get(f"{base_url_v2}/system-users/{su['id']}").json()
    assert detail["deleted_at"] is not None
    assert detail["access_keys"] == []
    token = requests.post(
        f"{base_url_v2}/tokens",
        json={"grant_type": "access_key"},
        headers={"Authorization": f"Basic {key['access_key']}"},
    )
    assert token.status_code == 400


def test_正常系_ほかにも管理者がいるシステムユーザーは削除されず管理者から外れる(api, base_url, base_url_v2, admin, user1, user2):
    su = api.create_system_user(user1)
    user1.session.post(f"{base_url_v2}/system-users/{su['id']}/managers", json={"user_id": user2.id})

    response = _delete(admin.session, base_url, user1.id)

    assert response.status_code == 200
    detail = admin.session.get(f"{base_url_v2}/system-users/{su['id']}").json()
    assert detail["deleted_at"] is None
    assert detail["manager_ids"] == [user2.id]
    assert detail["owner_id"] == user1.id  # 作った人は記録として残る


def test_異常系_forceの値が不正なら422(base_url, admin, user1):
    response = _delete(admin.session, base_url, user1.id, force="yes")

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "enum",
                "loc": ["query", "force"],
                "msg": "Input should be '0' or '1'",
                "input": "yes",
                "ctx": {"expected": "'0' or '1'"},
            }
        ]
    }
