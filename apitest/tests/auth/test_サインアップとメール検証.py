import requests

from support.api import unique

SUBJECT_VALIDATION = "メールアドレスの検証用コードの通知"


def _sign_up(base_url, email, password):
    session = requests.Session()
    res = session.post(f"{base_url}/auth/sign-up", json={"email": email, "password": password})
    return session, res


def test_正常系_サインアップ後にメールのコードで検証できる(base_url, mailbox):
    email = f"{unique('signup')}@example.com"
    session, res = _sign_up(base_url, email, "signup-password")

    assert res.status_code == 201
    assert res.json()["email"] == email
    assert res.json()["validated"] is False
    assert session.get(f"{base_url}/auth/sign-in").json()["validated"] is False

    assert session.post(f"{base_url}/auth/validate-code").status_code == 201
    code = mailbox.wait_for(email, SUBJECT_VALIDATION).validation_code()

    res = session.post(f"{base_url}/auth/validate-email", json={"code": code})

    assert res.status_code == 201
    assert session.get(f"{base_url}/auth/sign-in").json()["validated"] is True


def test_異常系_誤ったコードでは検証できない(base_url, mailbox):
    email = f"{unique('signup')}@example.com"
    session, _ = _sign_up(base_url, email, "signup-password")
    session.post(f"{base_url}/auth/validate-code")
    code = mailbox.wait_for(email, SUBJECT_VALIDATION).validation_code()
    wrong = "000000" if code != "000000" else "111111"

    res = session.post(f"{base_url}/auth/validate-email", json={"code": wrong})

    assert res.status_code == 400
    assert session.get(f"{base_url}/auth/sign-in").json()["validated"] is False


def test_正常系_3回間違えるとコードが再発行されメールが届く(base_url, mailbox):
    email = f"{unique('signup')}@example.com"
    session, _ = _sign_up(base_url, email, "signup-password")
    session.post(f"{base_url}/auth/validate-code")
    first = mailbox.wait_for(email, SUBJECT_VALIDATION).validation_code()
    wrong = "000000" if first != "000000" else "111111"

    statuses = [
        session.post(f"{base_url}/auth/validate-email", json={"code": wrong}).status_code
        for _ in range(3)
    ]

    assert statuses == [400, 400, 400]
    second = mailbox.wait_for(email, SUBJECT_VALIDATION, count=2).validation_code()
    res = session.post(f"{base_url}/auth/validate-email", json={"code": second})
    assert res.status_code == 201


def test_異常系_同じメールアドレスでは重複登録できない(base_url, user1):
    _, res = _sign_up(base_url, user1.email, "another-password")

    assert res.status_code == 409


def test_異常系_短すぎるパスワードでは登録できない(base_url):
    _, res = _sign_up(base_url, f"{unique('signup')}@example.com", "short")

    assert res.status_code == 400


def test_正常系_サインアップのレスポンス(base_url):
    email = f"{unique('signup')}@example.com"

    _, res = _sign_up(base_url, email, "signup-password")

    assert res.json() == {"user_id": res.json()["user_id"], "email": email, "validated": False}


def test_異常系_メールアドレスの形式が不正では登録できない(base_url):
    _, res = _sign_up(base_url, "test@gmail", "signup-password")

    assert res.status_code == 400
    assert res.json() == {
        "detail": [
            {"name": "email", "type": "value_error", "msg": "正しいメールアドレスを入力してください。"}
        ]
    }


def test_異常系_短すぎるパスワードのエラー内容(base_url):
    _, res = _sign_up(base_url, f"{unique('signup')}@example.com", "pass")

    assert res.json() == {
        "detail": [
            {"name": "password", "type": "string_too_short", "msg": "8文字以上で入力してください。"}
        ]
    }


def test_異常系_未サインインでは検証コードを発行できない(base_url, anonymous):
    res = anonymous.post(f"{base_url}/auth/validate-code")

    assert res.status_code == 401
    assert "UTK102" in res.json()["detail"]


def test_異常系_誤ったコードは2回まではUAU004で3回目はUAU005(base_url, mailbox):
    email = f"{unique('signup')}@example.com"
    session, _ = _sign_up(base_url, email, "signup-password")
    session.post(f"{base_url}/auth/validate-code")
    code = mailbox.wait_for(email, SUBJECT_VALIDATION).validation_code()
    wrong = "000000" if code != "000000" else "111111"

    details = [
        session.post(f"{base_url}/auth/validate-email", json={"code": wrong}).json()["detail"]
        for _ in range(3)
    ]

    assert "UAU004" in details[0]
    assert "UAU004" in details[1]
    assert "UAU005" in details[2]


def test_正常系_検証コードのメール本文(base_url, mailbox):
    email = f"{unique('signup')}@example.com"
    session, _ = _sign_up(base_url, email, "signup-password")
    session.post(f"{base_url}/auth/validate-code")

    mail = mailbox.wait_for(email, SUBJECT_VALIDATION)

    code = mail.validation_code()
    assert (
        "あなたのメールアドレスで新規ユーザが作成されました。\n"
        "メールアドレスの検証が必要なため、サイトで以下の6桁のコードを入力してください。\n\n"
        f"コード: [{code}]\n"
        "有効期限は10分間です。"
    ) in mail.text


def test_異常系_コードを発行していないと検証できない(api, base_url):
    session, _ = api.sign_up()

    res = session.post(f"{base_url}/auth/validate-email", json={"code": "123456"})

    assert res.status_code == 400
    assert res.json() == {"detail": "[UAU006] 検証用コードが存在しません。"}


def test_異常系_未サインインではメールアドレスを検証できない(base_url, anonymous):
    res = anonymous.post(f"{base_url}/auth/validate-email", json={"code": "123456"})

    assert res.status_code == 401
    assert res.json() == {"detail": "[UTK102] トークンがありません。"}
