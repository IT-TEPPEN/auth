import pytest

def test_正常系_所有者で絞り込むと自分のシステムユーザーだけが返る(
    base_url_v2, api, user1, user2
):
    mine = [api.create_system_user(user1) for _ in range(3)]
    api.create_system_user(user2)

    response = user1.session.get(
        f"{base_url_v2}/system-users", params={"owner_id": user1.id}
    )

    assert response.status_code == 200
    data = response.json()
    assert data["total_count"] == 3
    assert {d["id"]: d["username"] for d in data["system_users"]} == {
        m["id"]: m["username"] for m in mine
    }


def test_正常系_管理者は全ユーザーのシステムユーザーを取得できる(
    base_url_v2, api, admin, user1, user2
):
    a = api.create_system_user(user1)
    b = api.create_system_user(user2)

    response = admin.session.get(f"{base_url_v2}/system-users")

    assert response.status_code == 200
    data = response.json()
    ids = {d["id"] for d in data["system_users"]}
    assert {a["id"], b["id"]} <= ids
    assert data["total_count"] == len(data["system_users"])


def test_正常系_削除済みのシステムユーザーは既定では含まれない(
    base_url_v2, user1, sysuser_without_keys, deleted_sysuser
):
    response = user1.session.get(
        f"{base_url_v2}/system-users", params={"owner_id": user1.id}
    )

    assert response.status_code == 200
    ids = {d["id"] for d in response.json()["system_users"]}
    assert sysuser_without_keys["id"] in ids
    assert deleted_sysuser["id"] not in ids


def test_仕様確認_一般ユーザーも他人のシステムユーザーを一覧で参照できる(
    base_url_v2, api, user1, user2
):
    """現状の実装の動きを記録するテスト。意図した仕様かは要確認。"""
    others = api.create_system_user(user2)

    response = user1.session.get(
        f"{base_url_v2}/system-users", params={"owner_id": user2.id}
    )

    assert response.status_code == 200
    assert [d["id"] for d in response.json()["system_users"]] == [others["id"]]


def test_異常系_未サインインでは取得できない(base_url_v2, anonymous):
    response = anonymous.get(f"{base_url_v2}/system-users")

    assert response.status_code == 401


def _listed(session, base_url_v2, **params):
    res = session.get(f"{base_url_v2}/system-users", params=params)
    assert res.status_code == 200, res.text
    return {d["id"] for d in res.json()["system_users"]}


def test_正常系_削除済みのシステムユーザーは絞り込みで取得できる(
    base_url_v2, user1, sysuser_without_keys, deleted_sysuser
):
    alive, deleted = sysuser_without_keys["id"], deleted_sysuser["id"]

    # 削除すると無効にもなるので、is_active も外して絞り込む
    assert _listed(user1.session, base_url_v2, owner_id=user1.id, is_active="all", is_deleted="true") == {deleted}
    assert _listed(user1.session, base_url_v2, owner_id=user1.id, is_active="all", is_deleted="all") == {alive, deleted}
    assert _listed(user1.session, base_url_v2, owner_id=user1.id, is_active="false", is_deleted="all") == {deleted}
    assert _listed(user1.session, base_url_v2, owner_id=user1.id, is_deleted="true") == set()


@pytest.mark.parametrize("name", ["is_active", "is_deleted"])
def test_異常系_絞り込みの値が不正なら422(base_url_v2, user1, name):
    response = user1.session.get(f"{base_url_v2}/system-users", params={name: "maybe"})

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "enum",
                "loc": ["query", name],
                "msg": "Input should be 'all', 'true' or 'false'",
                "input": "maybe",
                "ctx": {"expected": "'all', 'true' or 'false'"},
            }
        ]
    }
