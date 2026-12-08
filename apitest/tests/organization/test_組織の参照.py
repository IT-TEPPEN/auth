import requests

MSG_NOT_FOUND = "[UOR002] 組織が見つかりません。"


def _by_id(items):
    return sorted(items, key=lambda o: o["id"])


def test_正常系_組織一覧に作成した組織が親子関係つきで含まれる(base_url, user1, org_tree):
    response = user1.session.get(f"{base_url}/organizations")

    assert response.status_code == 200
    listed = {o["id"]: o for o in response.json()}
    for org in org_tree.all():
        assert listed[org["id"]] == {"id": org["id"], "name": org["name"], "parent": org["parent"]}
    assert org_tree.root["parent"] is None
    assert org_tree.team_a["parent"] == org_tree.industry["id"]


def test_正常系_組織の詳細に所属メンバーが含まれる(api, base_url, admin, user1, user2, new_user, org_tree):
    api.assign_member(admin, org_tree.logistics["id"], user1.id)
    api.assign_member(admin, org_tree.logistics["id"], user2.id)
    api.assign_member(admin, org_tree.root["id"], new_user().id)

    response = user1.session.get(f"{base_url}/organizations/{org_tree.logistics['id']}")

    assert response.status_code == 200
    data = response.json()
    assert {k: data[k] for k in ("id", "name", "parent")} == {
        "id": org_tree.logistics["id"],
        "name": "物流ソリューション課",
        "parent": org_tree.root["id"],
    }
    assert sorted(u["id"] for u in data["users"]) == sorted([user1.id, user2.id])
    assert set(data["users"][0]) == {"id", "employee_num", "last_name", "first_name", "phs_number"}


def test_異常系_存在しない組織の詳細は404(base_url, user1):
    response = user1.session.get(f"{base_url}/organizations/99999999")

    assert response.status_code == 404
    assert response.json() == {"detail": MSG_NOT_FOUND}


def test_正常系_子組織の取得は自分自身と配下の全組織を返す(base_url, user1, org_tree):
    def children(org):
        res = user1.session.get(f"{base_url}/organizations/{org['id']}/children")
        assert res.status_code == 200
        return [o["id"] for o in _by_id(res.json())]

    assert children(org_tree.root) == sorted(o["id"] for o in org_tree.all())
    assert children(org_tree.industry) == sorted(
        [org_tree.industry["id"], org_tree.team_a["id"], org_tree.team_b["id"]]
    )
    assert children(org_tree.team_a) == [org_tree.team_a["id"]]


def test_異常系_存在しない組織の子組織は404(base_url, user1):
    response = user1.session.get(f"{base_url}/organizations/99999999/children")

    assert response.status_code == 404
    assert response.json() == {"detail": MSG_NOT_FOUND}


def test_正常系_親組織の取得は最上位から自分自身までを返す(base_url, user1, org_tree):
    def parents(org):
        res = user1.session.get(f"{base_url}/organizations/{org['id']}/parents")
        assert res.status_code == 200
        return [o["id"] for o in res.json()]

    assert parents(org_tree.root) == [org_tree.root["id"]]
    assert parents(org_tree.logistics) == [org_tree.root["id"], org_tree.logistics["id"]]
    assert parents(org_tree.team_a) == [
        org_tree.root["id"],
        org_tree.industry["id"],
        org_tree.team_a["id"],
    ]


def test_異常系_存在しない組織の親組織は404(base_url, user1):
    response = user1.session.get(f"{base_url}/organizations/99999999/parents")

    assert response.status_code == 404
    assert response.json() == {"detail": MSG_NOT_FOUND}


def test_正常系_組織に所属するユーザー一覧(api, base_url, admin, user1, org_tree):
    api.assign_member(admin, org_tree.root["id"], user1.id)

    members = user1.session.get(f"{base_url}/organizations/{org_tree.root['id']}/members")
    empty = user1.session.get(f"{base_url}/organizations/{org_tree.team_a['id']}/members")

    assert members.status_code == 200
    assert [m["id"] for m in members.json()] == [user1.id]
    member = members.json()[0]
    assert member["email"] == user1.email
    assert member["organization_id"] == org_tree.root["id"]
    assert member["organization_name"] == org_tree.root["name"]
    assert empty.status_code == 200
    assert empty.json() == []


def test_仕様確認_未サインインでも組織とメンバーを参照できる(api, base_url, admin, user1, org_tree):
    """現状の動き。メンバーのメールアドレスまで誰でも取得できる点は要検討。"""
    api.assign_member(admin, org_tree.root["id"], user1.id)

    assert requests.get(f"{base_url}/organizations").status_code == 200
    assert requests.get(f"{base_url}/organizations/{org_tree.root['id']}").status_code == 200
    members = requests.get(f"{base_url}/organizations/{org_tree.root['id']}/members")
    assert members.status_code == 200
    assert members.json()[0]["email"] == user1.email


def test_仕様確認_存在しない組織のメンバー一覧は空(base_url):
    """現状の動き。ほかの参照 API と違い 404 にならない。"""
    response = requests.get(f"{base_url}/organizations/99999999/members")

    assert response.status_code == 200
    assert response.json() == []
