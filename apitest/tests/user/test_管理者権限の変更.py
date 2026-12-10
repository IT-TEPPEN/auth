MSG_NOT_ALLOWED = "[UAU103] ユーザの権限変更権限がありません。"


def test_正常系_管理者は他のユーザーを管理者にでき解除もできる(base_url, admin, user1):
    response = admin.session.patch(f"{base_url}/users/{user1.id}/admin/1")

    assert response.status_code == 200
    assert response.json()["id"] == user1.id
    assert response.json()["is_admin"] is True

    response = admin.session.patch(f"{base_url}/users/{user1.id}/admin/0")

    assert response.status_code == 200
    assert response.json()["is_admin"] is False


def test_正常系_管理者にされたユーザーは管理者の操作ができる(api, base_url, admin, user1):
    admin.session.patch(f"{base_url}/users/{user1.id}/admin/1")
    promoted = api.sign_in(user1.email, user1.password)  # 新しいトークンで権限を反映

    assert promoted.is_admin is True
    api.create_user(promoted)


def test_異常系_一般ユーザーは他人の権限を変更できない(base_url, user1, user2):
    response = user1.session.patch(f"{base_url}/users/{user2.id}/admin/1")

    assert response.status_code == 403
    assert response.json()["detail"] == MSG_NOT_ALLOWED


def test_異常系_一般ユーザーは自分を管理者にできない(base_url, user1):
    response = user1.session.patch(f"{base_url}/users/{user1.id}/admin/1")

    assert response.status_code == 403
    assert response.json()["detail"] == MSG_NOT_ALLOWED


def test_異常系_存在しないユーザーの権限は変更できない(base_url, admin):
    response = admin.session.patch(f"{base_url}/users/123456789/admin/1")

    assert response.status_code == 404
    assert response.json()["detail"] == "[UAU013] 指定されたユーザは存在しません。"


def test_異常系_管理者は自分自身の権限を変更できない(base_url, admin):
    response = admin.session.patch(f"{base_url}/users/{admin.id}/admin/0")

    assert response.status_code == 400
    assert response.json()["detail"] == "[UAU014] 自身の権限を変更することはできません。"


def test_異常系_未サインインでは権限を変更できない(base_url, anonymous, user1):
    response = anonymous.patch(f"{base_url}/users/{user1.id}/admin/1")

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


def test_異常系_整数でない指定は422(base_url, admin, user1):
    response = admin.session.patch(f"{base_url}/users/{user1.id}/admin/abc")

    assert response.status_code == 422
    assert response.json()["detail"][0]["type"] == "int_parsing"
    assert response.json()["detail"][0]["loc"] == ["path", "is_admin"]


def test_仕様確認_1以外の指定はすべて解除になる(base_url, admin, user1):
    """現状の動き。0・1 以外を断るかは docs/follow-ups.md で決める（active は 422 にした）。"""
    admin.session.patch(f"{base_url}/users/{user1.id}/admin/1")

    response = admin.session.patch(f"{base_url}/users/{user1.id}/admin/2")

    assert response.status_code == 200
    assert response.json()["is_admin"] is False
