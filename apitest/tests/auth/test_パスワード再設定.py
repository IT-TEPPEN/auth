import requests

from support.api import SUBJECT_NEW_USER, SUBJECT_RESET_PASSWORD, unique


def test_正常系_再設定メールのリンクからパスワードを変更できる(api, base_url, mailbox, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    mail = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2)  # 1通目は準備時のもの
    assert mail.to == [user1.email]

    api.reset_password_with_code(mail.link_code(), "brand-new-password")

    api.sign_in(user1.email, "brand-new-password")
    old = requests.post(
        f"{base_url}/auth/sign-in", json={"email": user1.email, "password": user1.password}
    )
    assert old.status_code == 400


def test_正常系_パスワードを再設定するとサインイン中の端末はサインアウトされる(api, base_url, mailbox, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    mail = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2)

    api.reset_password_with_code(mail.link_code(), "brand-new-password")

    assert user1.session.post(f"{base_url}/auth/refresh").status_code == 401


def test_異常系_再設定コードは一度しか使えない(api, base_url, mailbox, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    code = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2).link_code()
    api.reset_password_with_code(code, "first-new-password")

    response = requests.get(f"{base_url}/auth/validate-code", params={"code": code})

    assert response.status_code == 404


def test_異常系_でたらめな再設定コードは拒否される(base_url):
    response = requests.get(f"{base_url}/auth/validate-code", params={"code": "x" * 64})

    assert response.status_code == 404


def test_異常系_確認前の再設定トークンなしではパスワードを設定できない(base_url, anonymous):
    response = anonymous.post(f"{base_url}/auth/reset-password", json={"password": "p" * 10})

    assert response.status_code == 404


def test_仕様確認_未登録のメールアドレスには404を返す(base_url):
    """現状の動き。登録の有無が外から分かってしまう点は要検討。"""
    response = requests.post(
        f"{base_url}/auth/reset-password-send-url",
        json={"email": f"{unique('nobody')}@example.com"},
    )

    assert response.status_code == 404


def test_正常系_管理者がユーザーを作成すると通知メールが届く(api, mailbox, admin):
    created = api.create_user(admin)

    mail = mailbox.wait_for(created["email"], SUBJECT_NEW_USER)

    assert created["validated"] is True
    assert mail.link_code()


def test_正常系_新規ユーザーは通知メールのリンクからパスワードを設定できる(
    api, mailbox, admin
):
    created = api.create_user(admin)
    code = mailbox.wait_for(created["email"], SUBJECT_NEW_USER).link_code()

    api.reset_password_with_code(code, "first-password")

    api.sign_in(created["email"], "first-password")


def test_正常系_再設定メールの本文(base_url, mailbox, settings, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    mail = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2)

    code = mail.link_code()
    assert (
        "パスワード再設定のリクエストがありました。\n"
        "以下のリンクからパスワードを再設定してください。\n\n"
        f"リンク: http://{settings.ap_host}/vaildate-password-reset-code?code={code}\n"
        "※リンクの有効期限は10分です。"
    ) in mail.text


def test_正常系_コード確認でreset_tokenのCookieが設定される(base_url, mailbox, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    code = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2).link_code()
    session = requests.Session()

    res = session.get(f"{base_url}/auth/validate-code", params={"code": code})

    assert res.status_code == 200
    assert session.cookies.get("reset_token")


def test_異常系_短すぎるパスワードには再設定できない(base_url, mailbox, user1):
    requests.post(f"{base_url}/auth/reset-password-send-url", json={"email": user1.email})
    code = mailbox.wait_for(user1.email, SUBJECT_RESET_PASSWORD, count=2).link_code()
    session = requests.Session()
    session.get(f"{base_url}/auth/validate-code", params={"code": code})

    res = session.post(f"{base_url}/auth/reset-password", json={"password": "short"})

    assert res.status_code == 400
    assert res.json() == {
        "detail": [
            {"msg": "8文字以上で入力してください。", "name": "password", "type": "string_too_short"}
        ]
    }


def test_異常系_再設定コードを指定しないと404(base_url):
    response = requests.get(f"{base_url}/auth/validate-code")

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU009] 指定されたパスワードリセットトークンは存在しません。"}
