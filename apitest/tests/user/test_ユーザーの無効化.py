"""PATCH /api/users/{id}/active/{is_active}: 管理者がユーザーを無効にし、有効に戻す（ADR-013、1.2.0 から）。"""

import pytest
import requests

from support.api import SUBJECT_RESET_PASSWORD
from support.helpers import original_user_fields

MSG_SIGN_IN_FAILED = "[UAU007] メールアドレスもしくはパスワードが間違っています。"
MSG_NO_REFRESH_SESSION = "[UTK104] 有効なリフレッシュトークンが見つかりませんでした。"


def _set_active(session, base_url, user_id, flag):
    return session.patch(f"{base_url}/users/{user_id}/active/{flag}")


def _deactivate(admin, base_url, user):
    res = _set_active(admin.session, base_url, user.id, 0)
    assert res.status_code == 200, res.text
    return res


def _sign_in(base_url, user):
    return requests.post(
        f"{base_url}/auth/sign-in", json={"email": user.email, "password": user.password}
    )


def _listed_ids(base_url, **params):
    res = requests.get(f"{base_url}/users", params=params)
    assert res.status_code == 200, res.text
    return {u["id"] for u in res.json()}


# ---- API そのもの -----------------------------------------------------------


def test_正常系_管理者はユーザーを無効にでき有効に戻せる(base_url, admin, user1):
    before = admin.session.get(f"{base_url}/users/{user1.id}").json()

    response = _set_active(admin.session, base_url, user1.id, 0)

    assert response.status_code == 200
    assert response.json()["status"] == "deactivated"
    assert original_user_fields(response.json()) == original_user_fields(before)

    response = _set_active(admin.session, base_url, user1.id, 1)

    assert response.status_code == 200
    assert response.json()["status"] == "active"
    assert original_user_fields(response.json()) == original_user_fields(before)


@pytest.mark.parametrize("flag", [0, 1])
def test_正常系_同じ指定を繰り返しても変わらない(base_url, admin, user1, flag):
    if flag == 1:
        _deactivate(admin, base_url, user1)
    _set_active(admin.session, base_url, user1.id, flag)

    response = _set_active(admin.session, base_url, user1.id, flag)

    assert response.status_code == 200
    assert response.json()["status"] == ("active" if flag == 1 else "deactivated")


@pytest.mark.parametrize("flag", [0, 1])
def test_異常系_一般ユーザーは無効化も有効化もできない(base_url, user1, user2, flag):
    response = _set_active(user1.session, base_url, user2.id, flag)

    assert response.status_code == 403
    assert response.json() == {"detail": "[UAU107] ユーザの無効化・有効化の権限がありません。"}


def test_異常系_自分自身は無効にできない(base_url, admin):
    response = _set_active(admin.session, base_url, admin.id, 0)

    assert response.status_code == 400
    assert response.json() == {"detail": "[UAU018] 自身を無効化・有効化することはできません。"}


def test_異常系_起動時の管理者はほかの管理者でも無効にできない(api, base_url, admin, user1):
    admin.session.patch(f"{base_url}/users/{user1.id}/admin/1")
    other_admin = api.sign_in(user1.email, user1.password)

    response = _set_active(other_admin.session, base_url, admin.id, 0)

    assert response.status_code == 400
    assert response.json() == {"detail": "[UAU019] 起動時の管理者は無効化できません。"}
    assert api.sign_in(admin.email, admin.password).is_admin


def test_異常系_存在しないユーザーは無効にできない(base_url, admin):
    response = _set_active(admin.session, base_url, 987654321, 0)

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU013] 指定されたユーザは存在しません。"}


def test_異常系_未サインインでは無効にできない(base_url, anonymous, user1):
    response = _set_active(anonymous, base_url, user1.id, 0)

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


@pytest.mark.parametrize("raw", ["2", "-1", "abc", "true"])
def test_異常系_0と1以外の指定は422(base_url, admin, user1, raw):
    response = _set_active(admin.session, base_url, user1.id, raw)

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "literal_error",
                "loc": ["path", "is_active"],
                "msg": "Input should be 0 or 1",
                "input": raw,
                "ctx": {"expected": "0 or 1"},
            }
        ]
    }
    assert admin.session.get(f"{base_url}/users/{user1.id}").json()["status"] == "active"


# ---- 無効にしたときの影響 ---------------------------------------------------


def test_正常系_無効にしたユーザーはパスワード誤りと同じ応答でサインインできない(base_url, admin, user1):
    _deactivate(admin, base_url, user1)

    response = _sign_in(base_url, user1)

    assert response.status_code == 400
    assert response.json() == {"detail": MSG_SIGN_IN_FAILED}


def test_正常系_無効にすると認証アプリのリフレッシュトークンが使えなくなる(base_url, admin, user1):
    _deactivate(admin, base_url, user1)

    response = user1.session.post(f"{base_url}/auth/refresh")

    assert response.status_code == 401
    assert response.json() == {"detail": MSG_NO_REFRESH_SESSION}


def test_正常系_無効にすると他アプリ用のリフレッシュトークンが使えなくなる(base_url, admin, user1):
    issued = user1.session.post(f"{base_url}/tokens", json={"usecase": "app1"}).json()
    _deactivate(admin, base_url, user1)

    response = requests.post(
        f"{base_url}/tokens/refresh",
        json={"usecase": "app1"},
        headers={"Authorization": f"Bearer {issued['refresh_token']}"},
    )

    assert response.status_code == 401
    assert response.json() == {"detail": MSG_NO_REFRESH_SESSION}


def test_正常系_無効にするとリフレッシュセッションがすべて消える(base_url, admin, user1):
    for usecase in ("app1", "app2"):
        assert user1.session.post(f"{base_url}/tokens", json={"usecase": usecase}).status_code == 200
    _deactivate(admin, base_url, user1)

    sessions = admin.session.get(f"{base_url}/tokens").json()

    assert [s for s in sessions if s["user_id"] == user1.id] == []


def test_仕様確認_発行済みのアクセストークンは期限まで使える(base_url, admin, user1):
    """ADR-013 の決めごと。トークンを確かめるだけのアプリでは、期限より早くは止められない。"""
    _deactivate(admin, base_url, user1)

    response = user1.session.get(f"{base_url}/auth/sign-in")

    assert response.status_code == 200
    assert response.json()["id"] == user1.id


def test_正常系_発行済みのアクセストークンでも他アプリ用のトークンは発行されない(base_url, admin, user1):
    _deactivate(admin, base_url, user1)

    response = user1.session.post(f"{base_url}/tokens", json={"usecase": "app1"})

    assert response.status_code == 401
    assert response.json() == {"detail": MSG_NO_REFRESH_SESSION}


def test_正常系_無効にしたユーザーには再設定メールを送らない(base_url, mailbox, admin, user1, user2):
    sent = len(mailbox.messages_to(user1.email))
    _deactivate(admin, base_url, user1)

    response = requests.post(
        f"{base_url}/auth/reset-password-send-url", json={"email": user1.email}
    )

    # 有効なときと同じ応答にして、無効かどうかを外から見分けさせない
    assert response.status_code == 201
    # 届かないことは、あとから user2 に送ったメールが届くまで待ってから確かめる
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user2.email})
    mailbox.wait_for(user2.email, SUBJECT_RESET_PASSWORD, count=2)
    assert len(mailbox.messages_to(user1.email)) == sent


def test_正常系_無効にする前に送った再設定のリンクは使えなくなる(base_url, mailbox, admin, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    code = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2).link_code()
    _deactivate(admin, base_url, user1)

    response = requests.get(f"{base_url}/auth/validate-code", params={"code": code})

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU009] 指定されたパスワードリセットトークンは存在しません。"}


def test_正常系_無効にする前に確認した再設定のトークンは使えなくなる(base_url, mailbox, admin, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    code = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2).link_code()
    session = requests.Session()
    assert session.get(f"{base_url}/auth/validate-code", params={"code": code}).status_code == 200
    _deactivate(admin, base_url, user1)

    response = session.post(f"{base_url}/auth/reset-password", json={"password": "brand-new-password"})

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU009] 指定されたパスワードリセットトークンは存在しません。"}
    assert _sign_in(base_url, user1).status_code == 400


# ---- 一覧と詳細 -------------------------------------------------------------


def test_正常系_ユーザー一覧には既定で有効なユーザーだけが出る(base_url, admin, user1, user2):
    _deactivate(admin, base_url, user1)

    assert _listed_ids(base_url, user_id=[user1.id, user2.id]) == {user2.id}
    assert _listed_ids(base_url, email=user1.email) == set()
    assert user1.id not in _listed_ids(base_url)


def test_正常系_状態で一覧を絞り込める(base_url, admin, user1, user2):
    _deactivate(admin, base_url, user1)
    ids = [user1.id, user2.id]

    assert _listed_ids(base_url, user_id=ids, status="deactivated") == {user1.id}
    assert _listed_ids(base_url, user_id=ids, status="active") == {user2.id}
    response = requests.get(f"{base_url}/users", params={"user_id": user1.id, "status": "deactivated"})
    assert [u["status"] for u in response.json()] == ["deactivated"]


def test_異常系_状態の指定が不正なら422(base_url):
    response = requests.get(f"{base_url}/users", params={"status": "locked"})

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "enum",
                "loc": ["query", "status"],
                "msg": "Input should be 'active', 'deactivated' or 'deleted'",
                "input": "locked",
                "ctx": {"expected": "'active', 'deactivated' or 'deleted'"},
            }
        ]
    }


def test_正常系_無効にしたユーザーも詳細は状態つきで返す(base_url, admin, user1):
    _deactivate(admin, base_url, user1)

    response = requests.get(f"{base_url}/users/{user1.id}")

    assert response.status_code == 200
    assert response.json()["id"] == user1.id
    assert response.json()["status"] == "deactivated"


def test_正常系_無効にしたユーザーは組織のメンバー一覧と詳細から外れる(api, base_url, admin, user1, user2):
    org = api.create_organization(admin)
    api.assign_member(admin, org["id"], user1.id)
    api.assign_member(admin, org["id"], user2.id)
    _deactivate(admin, base_url, user1)

    members = requests.get(f"{base_url}/organizations/{org['id']}/members").json()
    detail = requests.get(f"{base_url}/organizations/{org['id']}").json()

    assert [m["id"] for m in members] == [user2.id]
    assert [u["id"] for u in detail["users"]] == [user2.id]


def test_正常系_有効なユーザーの応答の状態はactive(api, base_url, admin, user1):
    org = api.create_organization(admin)

    responses = [
        requests.get(f"{base_url}/users/{user1.id}").json(),
        requests.get(f"{base_url}/users", params={"user_id": user1.id}).json()[0],
        api.assign_member(admin, org["id"], user1.id),
        requests.get(f"{base_url}/organizations/{org['id']}/members").json()[0],
        admin.session.patch(f"{base_url}/users/{user1.id}/admin/0").json(),
    ]

    assert [r["status"] for r in responses] == ["active"] * len(responses)


def test_正常系_ロックされたユーザーの状態はactiveのまま(base_url, user1):
    for _ in range(5):
        requests.post(f"{base_url}/auth/sign-in", json={"email": user1.email, "password": "wrong-password"})

    assert requests.get(f"{base_url}/users/{user1.id}").json()["status"] == "active"
    assert user1.id in _listed_ids(base_url, user_id=user1.id)


# ---- 有効に戻したとき -------------------------------------------------------


def test_正常系_有効に戻すとサインインできるが取り消したセッションは戻らない(base_url, admin, user1):
    old_session = user1.session.cookies.get("refresh_token")
    _deactivate(admin, base_url, user1)

    _set_active(admin.session, base_url, user1.id, 1)

    assert _sign_in(base_url, user1).status_code == 201
    replay = requests.post(f"{base_url}/auth/refresh", cookies={"refresh_token": old_session})
    assert replay.status_code == 401
    assert replay.json() == {"detail": MSG_NO_REFRESH_SESSION}


def test_正常系_有効に戻すと組織と権限とユーザー情報がそのまま残る(api, base_url, admin, user1):
    org = api.create_organization(admin)
    api.assign_member(admin, org["id"], user1.id)
    admin.session.patch(f"{base_url}/users/{user1.id}/admin/1")
    before = requests.get(f"{base_url}/users/{user1.id}").json()
    _deactivate(admin, base_url, user1)

    response = _set_active(admin.session, base_url, user1.id, 1)

    assert response.json() == before
    assert before["organization_id"] == org["id"]
    assert before["is_admin"] is True


# ---- システムユーザーの管理者を無効にするとき（ADR-013 の 6） -----------------


def test_異常系_ただ一人の管理者である動いているシステムユーザーがあると無効にできない(api, base_url, admin, user1):
    su = api.create_system_user(user1)

    response = _set_active(admin.session, base_url, user1.id, 0)

    assert response.status_code == 409
    assert response.json() == {
        "detail": "[UAU020] このユーザだけが管理するシステムユーザがあります。",
        "system_users": [{"id": su["id"], "username": su["username"]}],
    }
    assert requests.get(f"{base_url}/users/{user1.id}").json()["status"] == "active"


def test_正常系_止めてあるシステムユーザーだけなら無効にできる(api, base_url, base_url_v2, admin, user1):
    su = api.create_system_user(user1)
    user1.session.patch(f"{base_url_v2}/system-users/{su['id']}/active/0")

    response = _set_active(admin.session, base_url, user1.id, 0)

    assert response.status_code == 200


def test_正常系_強制で無効にするとシステムユーザーも止まり有効に戻しても止まったまま(
    api, base_url, base_url_v2, admin, user1
):
    su = api.create_system_user(user1, application_urls=["https://app.example.com"])
    key = api.create_access_key(user1, su["id"])

    response = admin.session.patch(f"{base_url}/users/{user1.id}/active/0", params={"force": "1"})

    assert response.status_code == 200
    assert admin.session.get(f"{base_url_v2}/system-users/{su['id']}").json()["is_active"] is False
    token = requests.post(
        f"{base_url_v2}/tokens",
        json={"grant_type": "access_key"},
        headers={"Authorization": f"Basic {key['access_key']}"},
    )
    assert token.status_code == 400
    assert token.json() == {"detail": "[UTK502] トークンを生成する対象のシステムユーザが見つかりません。"}

    _set_active(admin.session, base_url, user1.id, 1)

    assert admin.session.get(f"{base_url_v2}/system-users/{su['id']}").json()["is_active"] is False


def test_正常系_ほかにも有効な管理者がいれば無効にでき管理者のまま残る(api, base_url, base_url_v2, admin, user1, user2):
    su = api.create_system_user(user1)
    user1.session.post(f"{base_url_v2}/system-users/{su['id']}/managers", json={"user_id": user2.id})

    response = _set_active(admin.session, base_url, user1.id, 0)

    assert response.status_code == 200
    detail = admin.session.get(f"{base_url_v2}/system-users/{su['id']}").json()
    assert detail["is_active"] is True
    assert sorted(detail["manager_ids"]) == sorted([user1.id, user2.id])


def test_正常系_ロックされた管理者は管理者として数える(api, base_url, base_url_v2, admin, user1, user2):
    su = api.create_system_user(user1)
    user1.session.post(f"{base_url_v2}/system-users/{su['id']}/managers", json={"user_id": user2.id})
    for _ in range(5):
        requests.post(f"{base_url}/auth/sign-in", json={"email": user2.email, "password": "wrong-password"})

    response = _set_active(admin.session, base_url, user1.id, 0)

    assert response.status_code == 200
