from support.api import SUBJECT_NEW_USER, new_employee_num, unique


def test_正常系_管理者が作成したユーザーに案内メールが届く(api, mailbox, settings, admin):
    created = api.create_user(admin, phs_number="1111")

    mail = mailbox.wait_for(created["email"], SUBJECT_NEW_USER)

    assert set(created) == {"user_id", "email", "validated"}
    assert created["validated"] is True
    assert mail.subject == f"[共通認証アプリ] {SUBJECT_NEW_USER}"
    code = mail.link_code()
    assert (
        "あなたのメールアドレスで新規ユーザーが作成されました。\n"
        "以下のリセットパスワードページでパスワードを設定してください。\n\n"
        f"リンク: http://{settings.ap_host}/vaildate-password-reset-code?code={code}\n"
        "※リンクの有効期限は7日間です。"
    ) in mail.text
    assert len(code) == 64


def test_異常系_一般ユーザーはユーザーを作成できない(base_url, user1):
    response = user1.session.post(
        f"{base_url}/auth/users",
        json={
            "email": f"{unique('u')}@example.com",
            "employee_num": new_employee_num(),
            "last_name": "新規",
            "first_name": "遊佐",
        },
    )

    assert response.status_code == 403
    assert response.json() == {"detail": "[UAU101] ユーザの作成権限がありません。"}


def test_異常系_登録済みのメールアドレスでは作成できない(base_url, admin, user1):
    response = admin.session.post(
        f"{base_url}/auth/users",
        json={
            "email": user1.email,
            "employee_num": new_employee_num(),
            "last_name": "新規",
            "first_name": "遊佐",
        },
    )

    assert response.status_code == 409
    assert response.json() == {"detail": "[UAU002] 指定されたメールアドレスは既に登録されています。"}


def test_異常系_登録済みの社員番号では作成できない(api, base_url, admin):
    employee_num = new_employee_num()
    api.create_user(admin, employee_num=employee_num)

    response = admin.session.post(
        f"{base_url}/auth/users",
        json={
            "email": f"{unique('u')}@example.com",
            "employee_num": employee_num,
            "last_name": "新規",
            "first_name": "遊佐",
        },
    )

    assert response.status_code == 409
    assert response.json() == {"detail": "[UUI003] 指定された社員番号は既に登録されています。"}
