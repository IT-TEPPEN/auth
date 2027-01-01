import requests

from support.api import unique

MSG_SIGN_IN_FAILED = "[UAU007] メールアドレスもしくはパスワードが間違っています。"


def test_正常系_サインインするとトークンがHttpOnlyのCookieに保存される(base_url, user1):
    session = requests.Session()

    response = session.post(
        f"{base_url}/auth/sign-in", json={"email": user1.email, "password": user1.password}
    )

    assert response.status_code == 201
    cookies = {c.name: c for c in session.cookies}
    assert {"access_token", "refresh_token"} <= set(cookies)
    for name in ("access_token", "refresh_token"):
        assert cookies[name].has_nonstandard_attr("HttpOnly")


def test_正常系_サインイン状態を確認できる(base_url, user1):
    response = user1.session.get(f"{base_url}/auth/sign-in")

    assert response.status_code == 200
    data = response.json()
    assert data["id"] == user1.id
    assert data["email"] == user1.email
    assert data["validated"] is True
    assert data["is_admin"] is False


def test_異常系_パスワード誤りではサインインできない(base_url, anonymous, user1):
    response = anonymous.post(
        f"{base_url}/auth/sign-in", json={"email": user1.email, "password": "wrong-password"}
    )

    assert response.status_code == 400
    assert response.json() == {"detail": MSG_SIGN_IN_FAILED}
    assert "access_token" not in anonymous.cookies


def test_異常系_未登録のメールアドレスでも同じエラーを返す(base_url, anonymous):
    """登録の有無を推測されないよう、パスワード誤りと同じ応答であること。"""
    response = anonymous.post(
        f"{base_url}/auth/sign-in",
        json={"email": f"{unique('nobody')}@example.com", "password": "whatever-123"},
    )

    assert response.status_code == 400
    assert response.json() == {"detail": MSG_SIGN_IN_FAILED}


def test_異常系_未サインインではサインイン状態を取得できない(base_url, anonymous):
    response = anonymous.get(f"{base_url}/auth/sign-in")

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


def test_正常系_サインアウトするとCookieが消えリフレッシュできなくなる(base_url, user1):
    refresh_token = user1.session.cookies.get("refresh_token")

    response = user1.session.delete(f"{base_url}/auth/sign-in")

    assert response.status_code == 204
    assert "access_token" not in user1.session.cookies
    assert "refresh_token" not in user1.session.cookies

    # サインアウト前のリフレッシュトークンはもう使えない
    replay = requests.post(f"{base_url}/auth/refresh", cookies={"refresh_token": refresh_token})
    assert replay.status_code in (400, 401)


def test_正常系_リフレッシュでトークンが更新される(base_url, user1):
    old_access = user1.session.cookies.get("access_token")
    old_refresh = user1.session.cookies.get("refresh_token")

    response = user1.session.post(f"{base_url}/auth/refresh")

    assert response.status_code == 201
    assert user1.session.cookies.get("access_token") != old_access
    assert user1.session.cookies.get("refresh_token") != old_refresh
    assert user1.session.get(f"{base_url}/auth/sign-in").status_code == 200


def test_正常系_パスワードを変更すると新しいパスワードでのみサインインできる(api, base_url, user1):
    new_password = unique("new-pw")

    response = user1.session.patch(
        f"{base_url}/auth/password",
        json={"password": user1.password, "new_password": new_password},
    )

    assert response.status_code == 204
    api.sign_in(user1.email, new_password)
    old = requests.post(
        f"{base_url}/auth/sign-in", json={"email": user1.email, "password": user1.password}
    )
    assert old.status_code == 400


def test_正常系_パスワードを変更すると変更した端末のほかはサインアウトされる(api, base_url, user1):
    other = api.sign_in(user1.email, user1.password).session
    copied = {"refresh_token": user1.session.cookies.get("refresh_token")}

    user1.session.patch(
        f"{base_url}/auth/password",
        json={"password": user1.password, "new_password": unique("new-pw")},
    )

    assert other.post(f"{base_url}/auth/refresh").status_code == 401
    # 変更した端末から前に写し取られたトークンも使えない
    assert requests.post(f"{base_url}/auth/refresh", cookies=copied).status_code == 401
    assert user1.session.post(f"{base_url}/auth/refresh").status_code == 201


def test_異常系_現在のパスワードが違うとパスワードを変更できない(base_url, user1):
    response = user1.session.patch(
        f"{base_url}/auth/password",
        json={"password": "wrong-password", "new_password": unique("new-pw")},
    )

    assert response.status_code == 400


def test_異常系_メールアドレスの形式が不正でも同じエラーを返す(base_url, anonymous):
    response = anonymous.post(
        f"{base_url}/auth/sign-in", json={"email": "not-an-email", "password": "password"}
    )

    assert response.status_code == 400
    assert response.json() == {"detail": MSG_SIGN_IN_FAILED}


def test_異常系_パスワード変更_現在のパスワード誤りのメッセージ(base_url, user1):
    response = user1.session.patch(
        f"{base_url}/auth/password",
        json={"password": "wrong-password", "new_password": unique("new-pw")},
    )

    assert response.json() == {"detail": "[UAU012] パスワードが間違っています。"}


def test_異常系_パスワード変更_新しいパスワードが短い(base_url, user1):
    response = user1.session.patch(
        f"{base_url}/auth/password",
        json={"password": user1.password, "new_password": "short"},
    )

    assert response.status_code == 400
    assert response.json() == {
        "detail": [
            {"msg": "8文字以上で入力してください。", "name": "password", "type": "string_too_short"}
        ]
    }


def test_異常系_未サインインではパスワードを変更できない(base_url, anonymous):
    response = anonymous.patch(
        f"{base_url}/auth/password",
        json={"password": "password", "new_password": "password1234"},
    )

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


MSG_BAD_REFRESH_TOKEN = "[UTK303] Refresh Tokenのエラーが発生しました。"


def test_異常系_リフレッシュトークンなしではリフレッシュできない(base_url, anonymous):
    response = anonymous.post(f"{base_url}/auth/refresh")

    assert response.status_code == 401
    assert response.json() == {"detail": MSG_BAD_REFRESH_TOKEN}


def test_異常系_でたらめなリフレッシュトークンではリフレッシュできない(base_url):
    response = requests.post(f"{base_url}/auth/refresh", cookies={"refresh_token": "abc.def.ghi"})

    assert response.status_code == 401
    assert response.json() == {"detail": MSG_BAD_REFRESH_TOKEN}


def test_異常系_未サインインではサインアウトできない(base_url, anonymous):
    response = anonymous.delete(f"{base_url}/auth/sign-in")

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


def test_仕様確認_リフレッシュ前のリフレッシュトークンも使える(base_url, user1):
    """現状の動き。リフレッシュのたびに新しいセッションを作り、前のセッションを残す。"""
    old = user1.session.cookies.get("refresh_token")
    assert user1.session.post(f"{base_url}/auth/refresh").status_code == 201

    response = requests.post(f"{base_url}/auth/refresh", cookies={"refresh_token": old})

    assert response.status_code == 201


def test_仕様確認_サインアウトしてもリフレッシュ前のリフレッシュトークンは使える(base_url, user1):
    """現状の動き。サインアウトで消えるのは最後のセッションだけ。要検討（docs/follow-ups.md）。"""
    old = user1.session.cookies.get("refresh_token")
    assert user1.session.post(f"{base_url}/auth/refresh").status_code == 201
    assert user1.session.delete(f"{base_url}/auth/sign-in").status_code == 204

    response = requests.post(f"{base_url}/auth/refresh", cookies={"refresh_token": old})

    assert response.status_code == 201
