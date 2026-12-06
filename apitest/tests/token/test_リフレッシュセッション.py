"""他アプリ用トークンを発行すると作られるリフレッシュセッションの一覧と削除。"""

import pytest


@pytest.fixture
def sessions_of_user1(base_url, user1):
    """user1 が app1〜app3 向けにトークンを発行した状態。"""
    for i in (1, 2, 3):
        res = user1.session.post(f"{base_url}/tokens", json={"usecase": f"app{i}"})
        assert res.status_code == 200, res.text
    return user1


def _my_sessions(session, base_url):
    res = session.get(f"{base_url}/tokens/my")
    assert res.status_code == 200
    return res.json()


def test_正常系_自分のリフレッシュセッション一覧を取得できる(base_url, sessions_of_user1):
    user = sessions_of_user1

    data = _my_sessions(user.session, base_url)

    assert sorted(d["usecase"] for d in data) == ["app1", "app2", "app3"]
    for d in data:
        assert d["user_id"] == user.id
        assert d["email"] == user.email
        assert d["exp"] is None
        assert d["key"]
        assert d["last_name"] == "試験"
        assert d["first_name"] == "太郎"
        assert d["name"] == "試験 太郎"
        assert d["organization_id"] is None


def test_正常系_他人のセッションは自分の一覧に含まれない(base_url, sessions_of_user1, user2):
    user2.session.post(f"{base_url}/tokens", json={"usecase": "app9"})

    data = _my_sessions(user2.session, base_url)

    assert [d["usecase"] for d in data] == ["app9"]


def test_異常系_未サインインでは自分のセッション一覧を取得できない(base_url, anonymous):
    response = anonymous.get(f"{base_url}/tokens/my")

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_正常系_管理者は全ユーザーのセッションを取得できる(base_url, admin, sessions_of_user1):
    response = admin.session.get(f"{base_url}/tokens")

    assert response.status_code == 200
    mine = [d for d in response.json() if d["user_id"] == sessions_of_user1.id]
    assert sorted(d["usecase"] for d in mine) == ["app1", "app2", "app3"]


def test_異常系_一般ユーザーは全ユーザーのセッションを取得できない(base_url, user1):
    response = user1.session.get(f"{base_url}/tokens")

    assert response.status_code == 403
    assert response.json() == {"detail": "[UAU104] 全てのリフレッシュセッションの取得権限がありません。"}


def test_正常系_自分のセッションを削除できる(base_url, sessions_of_user1):
    user = sessions_of_user1
    before = [d["key"] for d in _my_sessions(user.session, base_url)]

    response = user.session.delete(f"{base_url}/tokens/my/key/{before[0]}")

    assert response.status_code == 204
    after = [d["key"] for d in _my_sessions(user.session, base_url)]
    assert sorted(after) == sorted(before[1:])


def test_異常系_未サインインではセッションを削除できない(base_url, anonymous):
    response = anonymous.delete(f"{base_url}/tokens/my/key/invalid_key")

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_正常系_他人のセッションのキーを指定しても削除されない(base_url, sessions_of_user1, user2):
    """削除は自分のセッションに限られる。他人のキーを指定してもエラーにはならず、何も消えない。"""
    key = _my_sessions(sessions_of_user1.session, base_url)[0]["key"]

    response = user2.session.delete(f"{base_url}/tokens/my/key/{key}")

    assert response.status_code == 204
    assert key in [d["key"] for d in _my_sessions(sessions_of_user1.session, base_url)]
