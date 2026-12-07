def _assign(session, base_url, org_id, user_id):
    return session.post(f"{base_url}/organizations/{org_id}/members", json={"user_id": user_id})


def test_正常系_メンバーを割り当てられ別の組織に付け替えもできる(base_url, admin, user1, org_tree):
    response = _assign(admin.session, base_url, org_tree.logistics["id"], user1.id)

    assert response.status_code == 201
    assert response.json()["id"] == user1.id
    assert response.json()["email"] == user1.email
    assert response.json()["organization_id"] == org_tree.logistics["id"]
    assert response.json()["organization_name"] == "物流ソリューション課"

    response = _assign(admin.session, base_url, org_tree.manufacturing["id"], user1.id)

    assert response.status_code == 201
    assert response.json()["organization_id"] == org_tree.manufacturing["id"]
    assert response.json()["organization_name"] == "製造ソリューション課"
    detail = admin.session.get(f"{base_url}/users/{user1.id}").json()
    assert detail["organization_id"] == org_tree.manufacturing["id"]


def test_異常系_一般ユーザーはメンバーを割り当てられない(base_url, user1, user2, org_tree):
    response = _assign(user1.session, base_url, org_tree.logistics["id"], user2.id)

    assert response.status_code == 403
    assert response.json() == {"detail": "[UAU105] 組織の割り当て権限がありません。"}


def test_異常系_存在しないユーザーは割り当てられない(base_url, admin, org_tree):
    response = _assign(admin.session, base_url, org_tree.logistics["id"], 99999999)

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU013] 指定されたユーザは存在しません。"}


def test_異常系_存在しない組織には割り当てられない(base_url, admin, user1):
    response = _assign(admin.session, base_url, 99999999, user1.id)

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU017] 割当先の組織が存在しないため、割り当てに失敗しました。"}


def test_異常系_未サインインでは割り当てられない(base_url, anonymous, user1, org_tree):
    response = _assign(anonymous, base_url, org_tree.logistics["id"], user1.id)

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


# ---- 割り当て解除 -----------------------------------------------------------


def test_正常系_メンバーの割り当てを解除できる(api, base_url, admin, user1, org_tree):
    api.assign_member(admin, org_tree.logistics["id"], user1.id)

    response = admin.session.delete(
        f"{base_url}/organizations/{org_tree.logistics['id']}/members/{user1.id}"
    )

    assert response.status_code == 204
    assert admin.session.get(f"{base_url}/users/{user1.id}").json()["organization_id"] is None
    members = admin.session.get(f"{base_url}/organizations/{org_tree.logistics['id']}/members")
    assert members.json() == []


def test_異常系_一般ユーザーは割り当てを解除できない(api, base_url, admin, user1, user2, org_tree):
    api.assign_member(admin, org_tree.logistics["id"], user2.id)

    response = user1.session.delete(
        f"{base_url}/organizations/{org_tree.logistics['id']}/members/{user2.id}"
    )

    assert response.status_code == 403
    assert response.json() == {"detail": "[UAU106] 組織の割り当て解除権限がありません。"}


def test_異常系_存在しないユーザーの割り当ては解除できない(base_url, admin, org_tree):
    response = admin.session.delete(
        f"{base_url}/organizations/{org_tree.logistics['id']}/members/99999999"
    )

    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU013] 指定されたユーザは存在しません。"}


def test_異常系_未サインインでは割り当てを解除できない(base_url, anonymous, user1, org_tree):
    response = anonymous.delete(
        f"{base_url}/organizations/{org_tree.logistics['id']}/members/{user1.id}"
    )

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_仕様確認_解除はパスの組織を見ずに今の所属から外す(api, base_url, admin, user1, org_tree):
    """現状の動き（docs/follow-ups.md）。所属していない組織を指定しても外れる。"""
    api.assign_member(admin, org_tree.logistics["id"], user1.id)

    response = admin.session.delete(
        f"{base_url}/organizations/{org_tree.manufacturing['id']}/members/{user1.id}"
    )

    assert response.status_code == 204
    assert admin.session.get(f"{base_url}/users/{user1.id}").json()["organization_id"] is None
