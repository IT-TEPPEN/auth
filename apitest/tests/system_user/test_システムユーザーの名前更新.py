from support.api import unique


def test_正常系_システムユーザー名の更新(base_url_v2, admin, sysuser_without_keys):
    url = f"{base_url_v2}/system-users/{sysuser_without_keys['id']}"
    new_name = unique("updated")

    response = admin.session.patch(url, json={"username": new_name})

    assert response.status_code == 200
    assert admin.session.get(url).json()["username"] == new_name


def test_正常系_所有者はシステムユーザー名を更新できる(base_url_v2, user1, sysuser_without_keys):
    url = f"{base_url_v2}/system-users/{sysuser_without_keys['id']}"
    new_name = unique("updated")

    response = user1.session.patch(url, json={"username": new_name})

    assert response.status_code == 200
    assert response.json()["username"] == new_name


def test_異常系_システムユーザー名の更新_無効な名前(base_url_v2, admin, sysuser_without_keys):
    url = f"{base_url_v2}/system-users/{sysuser_without_keys['id']}"

    response = admin.session.patch(url, json={"username": ""})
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

    response = admin.session.patch(url, json={"username": "a" * 65})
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


def test_異常系_システムユーザー名の更新_存在しないユーザー(base_url_v2, admin):
    response = admin.session.patch(
        f"{base_url_v2}/system-users/sysuser-99999999", json={"username": "new_name"}
    )

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


def test_異常系_オーナーもしくは管理者以外のユーザーがシステムユーザー名を更新(
    base_url_v2, user2, sysuser_without_keys
):
    response = user2.session.patch(
        f"{base_url_v2}/system-users/{sysuser_without_keys['id']}", json={"username": "new_name"}
    )

    assert response.status_code == 403
    assert response.json() == {"detail": "[USU309] システムユーザの更新は許可されていません。"}


def test_異常系_ほかのシステムユーザーと同じ名前には更新できない(api, base_url_v2, user1, user2, sysuser_without_keys):
    other = api.create_system_user(user2)

    response = user1.session.patch(
        f"{base_url_v2}/system-users/{sysuser_without_keys['id']}", json={"username": other["username"]}
    )

    assert response.status_code == 409
    assert response.json() == {"detail": "[USU003] 指定されたユーザ名は既に登録されています。"}


def test_異常系_削除済みのシステムユーザーは更新できない(base_url_v2, user1, deleted_sysuser):
    response = user1.session.patch(
        f"{base_url_v2}/system-users/{deleted_sysuser['id']}", json={"username": unique("updated")}
    )

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


def test_異常系_未サインインでは更新できない(base_url_v2, anonymous, sysuser_without_keys):
    response = anonymous.patch(
        f"{base_url_v2}/system-users/{sysuser_without_keys['id']}", json={"username": unique("updated")}
    )

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}
