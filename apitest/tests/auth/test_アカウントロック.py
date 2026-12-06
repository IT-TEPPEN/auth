import requests

SUBJECT_WARNING = "3回連続でログインに失敗しました"
SUBJECT_LOCKED = "アカウントがロックされました"


def _fail_sign_in(base_url, email, times):
    for _ in range(times):
        res = requests.post(
            f"{base_url}/auth/sign-in", json={"email": email, "password": "wrong-password"}
        )
        assert res.status_code == 400


def _sign_in_status(base_url, user):
    return requests.post(
        f"{base_url}/auth/sign-in", json={"email": user.email, "password": user.password}
    ).status_code


def test_正常系_3回連続で失敗すると警告メールが届く(base_url, mailbox, user1):
    _fail_sign_in(base_url, user1.email, 3)

    mailbox.wait_for(user1.email, SUBJECT_WARNING)
    # まだロックはされていない
    assert _sign_in_status(base_url, user1) == 201


def test_正常系_5回連続で失敗するとロックされ正しいパスワードでも入れない(
    base_url, mailbox, user1
):
    _fail_sign_in(base_url, user1.email, 5)

    mailbox.wait_for(user1.email, SUBJECT_LOCKED)
    assert _sign_in_status(base_url, user1) == 400


def test_正常系_ロックされてもパスワード再設定で解除できる(api, base_url, mailbox, user1):
    _fail_sign_in(base_url, user1.email, 5)
    mailbox.wait_for(user1.email, SUBJECT_LOCKED)

    api.set_password_by_reset_mail(user1.email, "unlocked-password")

    api.sign_in(user1.email, "unlocked-password")


def test_正常系_途中で成功すれば失敗回数はリセットされる(base_url, user1):
    _fail_sign_in(base_url, user1.email, 4)
    assert _sign_in_status(base_url, user1) == 201

    _fail_sign_in(base_url, user1.email, 4)

    assert _sign_in_status(base_url, user1) == 201


def test_正常系_警告メールの本文(base_url, mailbox, user1):
    _fail_sign_in(base_url, user1.email, 3)

    mail = mailbox.wait_for(user1.email, SUBJECT_WARNING)

    assert (
        "あなたのユーザーで3回連続でログインに失敗しました。\n"
        "5回連続でログインに失敗しいた場合、アカウントがロックされます。\n"
        "パスワードを忘れた場合は、パスワード再設定を行ってください。"
    ) in mail.text


def test_正常系_失敗と成功を交互に繰り返しても警告メールは届かない(base_url, mailbox, user1):
    for _ in range(5):
        _fail_sign_in(base_url, user1.email, 1)
        assert _sign_in_status(base_url, user1) == 201

    assert [m for m in mailbox.messages_to(user1.email) if SUBJECT_WARNING in m.subject] == []
