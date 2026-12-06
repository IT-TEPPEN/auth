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
