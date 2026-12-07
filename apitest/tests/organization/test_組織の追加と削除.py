from support.api import unique

MSG_DUPLICATED = "[UOR103] 同じ名前の組織が既に存在するため、組織の追加ができません。"


# ---- 追加 -------------------------------------------------------------------


def test_正常系_最上位の組織と子組織を追加できる(base_url, admin):
    name = unique("org")

    top = admin.session.post(f"{base_url}/organizations", json={"name": name})

    assert top.status_code == 201
    assert top.json() == {"id": top.json()["id"], "name": name, "parent": None}

    child = admin.session.post(
        f"{base_url}/organizations", json={"name": "子組織", "parent": top.json()["id"]}
    )

    assert child.status_code == 201
    assert child.json() == {"id": child.json()["id"], "name": "子組織", "parent": top.json()["id"]}


def test_異常系_存在しない親組織には追加できない(base_url, admin):
    response = admin.session.post(
        f"{base_url}/organizations", json={"name": unique("org"), "parent": 99999999}
    )

    assert response.status_code == 400
    assert response.json() == {"detail": "[UOR102] 親組織が存在しないため、組織の追加ができません。"}


def test_異常系_一般ユーザーは組織を追加できない(base_url, user1):
    response = user1.session.post(f"{base_url}/organizations", json={"name": unique("org")})

    assert response.status_code == 403
    assert response.json() == {"detail": "[UOR101] 組織の追加が許可されていません。"}


def test_異常系_最上位で同じ名前の組織は追加できない(api, base_url, admin):
    name = unique("org")
    api.create_organization(admin, name=name)

    response = admin.session.post(f"{base_url}/organizations", json={"name": name})

    assert response.status_code == 409
    assert response.json() == {"detail": MSG_DUPLICATED}


def test_異常系_同じ親の下で同じ名前の組織は追加できない(api, base_url, admin):
    parent = api.create_organization(admin)
    api.create_organization(admin, name="子組織", parent=parent["id"])

    response = admin.session.post(
        f"{base_url}/organizations", json={"name": "子組織", "parent": parent["id"]}
    )

    assert response.status_code == 409
    assert response.json() == {"detail": MSG_DUPLICATED}


def test_正常系_親が違えば同じ名前の組織を追加できる(api, admin):
    parent_a = api.create_organization(admin)
    parent_b = api.create_organization(admin)

    api.create_organization(admin, name="同名の課", parent=parent_a["id"])
    api.create_organization(admin, name="同名の課", parent=parent_b["id"])


def test_異常系_組織名が空(base_url, admin):
    response = admin.session.post(f"{base_url}/organizations", json={"name": ""})

    assert response.status_code == 400
    assert response.json() == {
        "detail": [{"msg": "1文字以上で入力してください。", "name": "name", "type": "string_too_short"}]
    }


def test_異常系_組織名が51文字(base_url, admin):
    response = admin.session.post(f"{base_url}/organizations", json={"name": "a" * 51})

    assert response.status_code == 400
    assert response.json() == {
        "detail": [{"msg": "50文字以内で入力してください。", "name": "name", "type": "string_too_long"}]
    }


def test_異常系_未サインインでは組織を追加できない(base_url, anonymous):
    response = anonymous.post(f"{base_url}/organizations", json={"name": unique("org")})

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


# ---- 削除 -------------------------------------------------------------------


def test_正常系_子組織のない組織を削除できる(base_url, admin, org_tree):
    response = admin.session.delete(f"{base_url}/organizations/{org_tree.team_a['id']}")

    assert response.status_code == 204
    ids = {o["id"] for o in admin.session.get(f"{base_url}/organizations").json()}
    assert org_tree.team_a["id"] not in ids
    assert org_tree.team_b["id"] in ids


def test_異常系_子組織がある組織は削除できない(base_url, admin, org_tree):
    response = admin.session.delete(f"{base_url}/organizations/{org_tree.industry['id']}")

    assert response.status_code == 400
    assert response.json() == {"detail": "[UOR105] 子組織が存在するため、組織の削除ができません。"}


def test_異常系_存在しない組織は削除できない(base_url, admin):
    response = admin.session.delete(f"{base_url}/organizations/99999999")

    assert response.status_code == 404
    assert response.json() == {"detail": "[UOR002] 組織が見つかりません。"}


def test_異常系_一般ユーザーは組織を削除できない(base_url, user1, org_tree):
    response = user1.session.delete(f"{base_url}/organizations/{org_tree.team_a['id']}")

    assert response.status_code == 403
    assert response.json() == {"detail": "[UOR104] 組織の削除が許可されていません。"}


def test_異常系_未サインインでは組織を削除できない(base_url, anonymous, org_tree):
    response = anonymous.delete(f"{base_url}/organizations/{org_tree.team_a['id']}")

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_仕様確認_メンバーのいる組織も削除でき所属は残る(api, base_url, admin, user1, org_tree):
    """現状の動き（docs/follow-ups.md）。削除した組織への所属が残る。"""
    api.assign_member(admin, org_tree.team_a["id"], user1.id)

    response = admin.session.delete(f"{base_url}/organizations/{org_tree.team_a['id']}")

    assert response.status_code == 204
    assert admin.session.get(f"{base_url}/users/{user1.id}").json()["organization_id"] == org_tree.team_a["id"]
