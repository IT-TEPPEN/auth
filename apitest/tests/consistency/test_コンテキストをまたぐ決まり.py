"""ある集約の決まりが、別のコンテキストの操作（ユーザーの無効化・削除、システムユーザーの削除）で崩れないか。

決まりの出どころ:
- アプリ：有効な持ち主が 1 人以上（ADR-026 の 1。ADR-013 のシステムユーザーの管理者と同じ決まり）
- グループ：有効な管理者がいなくなったら、項目をすべて停止にする（ADR-022 の 3、ADR-016 の 4）
- グループ：システムユーザーは 1 つのグループに入る（ADR-022 の 4）。消えたシステムユーザーは入っていない
"""

import pytest


# ---- アプリの持ち主（ADR-026 の 1） ----------------------------------------


@pytest.mark.known_bug("ユーザーの無効化が client コンテキストを見ず、有効な持ち主のいないアプリが残る")
def test_異常系_アプリのただ一人の持ち主は強制なしでは無効にできない(v3, admin, user1):
    app = v3.create_app(user1)

    response = v3.deactivate(admin, user1.id)

    assert response.status_code == 409
    owners = admin.session.get(f"{v3.base}/apps/{app['id']}").json()["owners"]
    assert owners == [user1.id]


@pytest.mark.known_bug("ユーザーの削除が client コンテキストを見ず、削除したアカウントだけが持ち主のアプリが残る")
def test_異常系_アプリのただ一人の持ち主は強制なしでは削除できない(v3, admin, user1):
    v3.create_app(user1)

    response = v3.delete_user(admin, user1.id)

    assert response.status_code == 409


def test_正常系_持ち主を外すときは有効な持ち主が残ることを確かめている(v3, admin, user1, user2):
    """比べるための対照：同じ決まりを、client の中の操作では守っている。"""
    app = v3.create_app(user1)
    user1.session.post(f"{v3.base}/apps/{app['id']}/owners", json={"account_id": user2.id})
    v3.deactivate(admin, user2.id)

    response = user1.session.delete(f"{v3.base}/apps/{app['id']}/owners/{user1.id}")

    assert response.status_code == 409
    assert response.json()["code"] == "UCA008"


# ---- 管理者のいないグループの項目（ADR-022 の 3、ADR-016 の 4） --------------


def test_正常系_ただ一人の管理者を強制で無効にするとグループの項目が止まる(v3, admin, user1, user2):
    group = v3.create_group(user1)
    v3.add_member(user1, group["id"], user2.id)
    assert v3.register_secret(user1, group["id"]).status_code == 201

    assert v3.deactivate(admin, user1.id).status_code == 409
    assert v3.deactivate(admin, user1.id, force=True).status_code == 200

    assert [item["status"] for item in v3.secrets_of(admin, group["id"])] == ["suspended"]


@pytest.mark.known_bug("停止は無効化した時点の項目にだけかかり、そのあとメンバーが登録した項目は使える状態で入る")
def test_異常系_管理者のいなくなったグループにメンバーが登録した項目も使える状態にならない(v3, admin, user1, user2):
    group = v3.create_group(user1)
    v3.add_member(user1, group["id"], user2.id)
    v3.register_secret(user1, group["id"])
    v3.deactivate(admin, user1.id, force=True)

    response = v3.register_secret(user2, group["id"])

    # 断るか、停止で入れるかのどちらかなら、「管理者のいないグループに使える項目がない」が保たれる
    if response.status_code == 201:
        assert response.json()["status"] == "suspended"
    else:
        assert response.status_code == 409
    assert {item["status"] for item in v3.secrets_of(admin, group["id"])} == {"suspended"}


def test_仕様確認_管理者のいなくなったグループの止めた項目もメンバーが差し替えられる(v3, admin, user1, user2):
    """停止は取り出しを断るだけ（ADR-016 の 2）。書き込みは止めないので、再開したときの値は止めたときと違いうる。"""
    group = v3.create_group(user1)
    v3.add_member(user1, group["id"], user2.id)
    item = v3.register_secret(user1, group["id"]).json()
    v3.deactivate(admin, user1.id, force=True)

    response = user2.session.post(f"{v3.base}/secrets/{item['id']}/versions", json={"secrets": {"token": "other"}})

    assert response.status_code == 200
    assert response.json()["status"] == "suspended"
    assert response.json()["version"] == 2


def test_仕様確認_強制で削除したただ一人の管理者はグループの管理者から外れ管理者が0人のグループが残る(v3, admin, user1, user2):
    group = v3.create_group(user1)
    v3.add_member(user1, group["id"], user2.id)

    assert v3.delete_user(admin, user1.id, force=True).status_code == 200

    detail = v3.group(admin, group["id"])
    assert detail["managers"] == []
    assert detail["members"] == [user2.id]


# ---- グループのシステムユーザー（ADR-022 の 4） -----------------------------


@pytest.mark.known_bug("システムユーザーを削除しても group_system_users に残る")
def test_異常系_削除したシステムユーザーはグループに残らない(api, v3, base_url_v2, user1):
    system_user = api.create_system_user(user1)
    group = v3.create_group(user1)
    assert v3.add_system_user(user1, group["id"], system_user["id"]).status_code == 200

    assert user1.session.delete(f"{base_url_v2}/system-users/{system_user['id']}").status_code == 204

    assert v3.group(user1, group["id"])["system_users"] == []


@pytest.mark.known_bug("ユーザーの強制削除で消えたシステムユーザーが、グループに残る")
def test_異常系_管理者の強制削除で消えたシステムユーザーはグループに残らない(api, v3, admin, base_url_v2, user1, user2):
    system_user = api.create_system_user(user1)
    group = v3.create_group(user1)
    v3.add_manager(user1, group["id"], user2.id)
    v3.add_system_user(user1, group["id"], system_user["id"])

    assert v3.delete_user(admin, user1.id, force=True).status_code == 200

    assert admin.session.get(f"{base_url_v2}/system-users/{system_user['id']}").json()["deleted_at"] is not None
    assert v3.group(user2, group["id"])["system_users"] == []


# ---- 版（楽観的な排他）の意味 ---------------------------------------------


@pytest.mark.known_bug("openapi の Group.version は「変えるたびに 1 増える」だが、名前と説明のときだけ上がる")
def test_異常系_グループの版はメンバーを足しても上がる(v3, user1, user2):
    group = v3.create_group(user1)

    after = v3.add_member(user1, group["id"], user2.id).json()

    assert after["updated_at"] != group["updated_at"]
    assert after["version"] == group["version"] + 1


# ---- 名前の重なり ----------------------------------------------------------


def test_仕様確認_項目の名前は前後の空白や全角だけが違えば同じグループに並ぶ(v3, admin, user1):
    group = v3.create_group(user1)

    statuses = [v3.register_secret(user1, group["id"], name).status_code for name in ["db", "db ", "ｄｂ", " "]]

    assert statuses == [201, 201, 201, 201]
    assert len(v3.secrets_of(admin, group["id"])) == 4


def test_正常系_同じ名前の項目は断る(v3, user1):
    group = v3.create_group(user1)
    v3.register_secret(user1, group["id"], "db")

    response = v3.register_secret(user1, group["id"], "db")

    assert response.status_code == 409
    assert response.json()["code"] == "USE005"

