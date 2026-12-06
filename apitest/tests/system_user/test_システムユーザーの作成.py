from support.api import unique


def test_正常系_管理者で作成可能(base_url_v2, admin):
    username = unique("sysuser")
    response = admin.session.post(
        f"{base_url_v2}/system-users",
        json={
            "username": username,
            "application_ids": ["DAI31-DAE", "Q3A0B-91D"],
            "application_urls": ["https://example.com", "https://example2.com"],
        },
    )

    assert response.status_code == 201
    data = response.json()
    assert data["id"].startswith("sysuser-")
    assert data["username"] == username
    assert data["owner_id"] == admin.id
    assert data["is_active"] is True
    assert data["created_at"] is not None
    assert data["updated_at"] is not None
    assert data["deleted_at"] is None
    assert data["access_keys"] == []
    # application_ids は受け付けるが、現状はレスポンスに反映されない
    assert data["applications"] == []
    assert data["application_urls"] == ["https://example.com", "https://example2.com"]


def test_正常系_一般ユーザーで作成可能(base_url_v2, user1):
    username = unique("sysuser")
    response = user1.session.post(f"{base_url_v2}/system-users", json={"username": username})

    assert response.status_code == 201
    data = response.json()
    assert data["id"].startswith("sysuser-")
    assert data["username"] == username
    assert data["owner_id"] == user1.id
    assert data["is_active"] is True
    assert data["deleted_at"] is None
    assert data["access_keys"] == []
    assert data["applications"] == []
    assert data["application_urls"] == []


def test_異常系_ユーザー名が空(base_url_v2, admin):
    response = admin.session.post(f"{base_url_v2}/system-users", json={"username": ""})

    assert response.status_code == 400
    assert response.json() == {
        "detail": [
            {
                "msg": "1文字以上で入力してください。",
                "name": "username",
                "type": "string_too_short",
            }
        ]
    }


def test_異常系_リクエストボディが空(base_url_v2, admin):
    response = admin.session.post(f"{base_url_v2}/system-users", json={})

    assert response.status_code == 400
    assert response.json() == {
        "detail": [
            {
                "msg": "1文字以上で入力してください。",
                "name": "username",
                "type": "string_too_short",
            }
        ]
    }


def test_異常系_ユーザー名が長すぎる(base_url_v2, admin):
    response = admin.session.post(f"{base_url_v2}/system-users", json={"username": "a" * 65})

    assert response.status_code == 400
    assert response.json() == {
        "detail": [
            {
                "msg": "64文字以内で入力してください。",
                "name": "username",
                "type": "string_too_long",
            }
        ]
    }


def test_正常系_ユーザー名は64文字まで登録可能(base_url_v2, admin):
    username = unique("s").ljust(64, "x")
    response = admin.session.post(f"{base_url_v2}/system-users", json={"username": username})

    assert response.status_code == 201
    assert response.json()["username"] == username


def test_異常系_ユーザー名が重複(base_url_v2, admin):
    username = unique("sysuser")
    first = admin.session.post(f"{base_url_v2}/system-users", json={"username": username})
    assert first.status_code == 201

    second = admin.session.post(f"{base_url_v2}/system-users", json={"username": username})

    assert second.status_code == 409
    assert second.json() == {"detail": "[USU003] 指定されたユーザ名は既に登録されています。"}


def test_異常系_未サインイン(base_url_v2, anonymous):
    response = anonymous.post(f"{base_url_v2}/system-users", json={"username": unique("s")})

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}
