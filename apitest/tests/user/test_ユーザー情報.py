import pytest
import requests

from support.api import new_employee_num, unique
from support.helpers import original_user_fields

MSG_NO_USER = "[UAU013] 指定されたユーザは存在しません。"
MSG_DUP_EMPLOYEE = "[UUI003] 指定された社員番号は既に登録されています。"


@pytest.fixture
def named_user(api, admin):
    """氏名・社員番号・PHS番号が分かっているユーザー。"""
    employee_num = new_employee_num()
    return api.new_user(
        admin, employee_num=employee_num, last_name="渡辺", first_name="三郎", phs_number="1234"
    ), employee_num


def _expected(user, employee_num, *, last="渡辺", first="三郎", phs="1234", is_admin=False,
              org_id=None, org_name=None):
    return {
        "id": user.id,
        "email": user.email,
        "employee_num": employee_num,
        "name": f"{last} {first}",
        "last_name": last,
        "first_name": first,
        "phs_number": phs,
        "is_admin": is_admin,
        "organization_id": org_id,
        "organization_name": org_name,
    }


# ---- 取得 -------------------------------------------------------------------


def test_正常系_ユーザーを取得できる(base_url, user1, named_user):
    user, employee_num = named_user

    response = user1.session.get(f"{base_url}/users/{user.id}")

    assert response.status_code == 200
    assert original_user_fields(response.json()) == _expected(user, employee_num)


def test_異常系_存在しないユーザーは404(base_url, user1):
    response = user1.session.get(f"{base_url}/users/987654321")

    assert response.status_code == 404
    assert response.json() == {"detail": MSG_NO_USER}


def test_正常系_ユーザー一覧に作成したユーザーが含まれる(base_url, user1, user2):
    response = user1.session.get(f"{base_url}/users")

    assert response.status_code == 200
    ids = {u["id"] for u in response.json()}
    assert {user1.id, user2.id} <= ids


def test_正常系_IDを複数指定して取得できる(base_url, user1, user2, new_user):
    new_user()  # 指定していないユーザーは含まれないこと

    response = user1.session.get(f"{base_url}/users", params={"user_id": [user1.id, user2.id]})

    assert response.status_code == 200
    assert sorted(u["id"] for u in response.json()) == sorted([user1.id, user2.id])


def test_正常系_メールアドレスを指定して取得できる(base_url, user1, named_user):
    user, employee_num = named_user

    response = user1.session.get(f"{base_url}/users", params={"email": user.email})

    assert response.status_code == 200
    assert [original_user_fields(u) for u in response.json()] == [_expected(user, employee_num)]


def test_正常系_存在しないメールアドレスを指定すると空(base_url, user1):
    response = user1.session.get(
        f"{base_url}/users", params={"email": f"{unique('nobody')}@example.com"}
    )

    assert response.status_code == 200
    assert response.json() == []


def test_正常系_組織未所属のユーザーだけを取得できる(api, base_url, admin, user1, user2):
    org = api.create_organization(admin)
    api.assign_member(admin, org["id"], user2.id)

    response = user1.session.get(f"{base_url}/users", params={"only_before_assign": "true"})

    assert response.status_code == 200
    ids = {u["id"] for u in response.json()}
    assert user1.id in ids
    assert user2.id not in ids
    assert all(u["organization_id"] is None for u in response.json())


def test_仕様確認_未サインインでもユーザー一覧と詳細を取得できる(base_url, user1):
    """現状の動き。メールアドレスを含む一覧が誰でも取得できる点は要検討。"""
    listed = requests.get(f"{base_url}/users")
    detail = requests.get(f"{base_url}/users/{user1.id}")

    assert listed.status_code == 200
    assert detail.status_code == 200
    assert detail.json()["email"] == user1.email


# ---- 自分の情報の更新 -------------------------------------------------------


def test_正常系_自分のユーザー情報を更新できる(base_url, named_user):
    user, _ = named_user
    employee_num = new_employee_num()

    response = user.session.patch(
        f"{base_url}/users",
        json={
            "employee_num": employee_num,
            "last_name": "松本",
            "first_name": "一郎",
            "phs_number": "1111",
        },
    )

    assert response.status_code == 200
    assert original_user_fields(response.json()) == _expected(user, employee_num, last="松本", first="一郎", phs="1111")
    # 保存されていること（サインイン状態の内容はトークンの再発行まで古いまま）
    assert user.session.get(f"{base_url}/users/{user.id}").json()["name"] == "松本 一郎"

    # PHS番号を省略すると削除される
    response = user.session.patch(
        f"{base_url}/users",
        json={"employee_num": employee_num, "last_name": "松本", "first_name": "一郎"},
    )

    assert response.status_code == 200
    assert response.json()["phs_number"] is None


def test_異常系_未サインインではユーザー情報を更新できない(base_url, anonymous):
    response = anonymous.patch(
        f"{base_url}/users",
        json={"employee_num": "1", "last_name": "a", "first_name": "b"},
    )

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_異常系_不正な入力値ではユーザー情報を更新できない(base_url, user1):
    response = user1.session.patch(
        f"{base_url}/users",
        json={
            "employee_num": "7" * 12,
            "last_name": "",
            "first_name": "一" * 51,
            "phs_number": "111",
        },
    )

    assert response.status_code == 400
    assert response.json() == {
        "detail": [
            {"type": "string_too_long", "name": "employee_num", "msg": "11文字以内で入力してください。"},
            {"type": "string_too_short", "name": "last_name", "msg": "1文字以上で入力してください。"},
            {"type": "string_too_long", "name": "first_name", "msg": "50文字以内で入力してください。"},
            {"type": "string_too_short", "name": "phs_number", "msg": "4文字以上で入力してください。"},
        ]
    }


def test_異常系_他人と同じ社員番号には更新できない(base_url, user1, named_user):
    _, others_employee_num = named_user

    response = user1.session.patch(
        f"{base_url}/users",
        json={"employee_num": others_employee_num, "last_name": "松本", "first_name": "一郎"},
    )

    assert response.status_code == 409
    assert response.json() == {"detail": MSG_DUP_EMPLOYEE}


# ---- サインアップ後のユーザー情報の登録 -------------------------------------


@pytest.fixture
def signed_up(api):
    """サインアップ直後（ユーザー情報が未登録）のセッションとメールアドレス。"""
    session, body = api.sign_up()
    return session, body


def test_正常系_サインアップ後にユーザー情報を登録できる(base_url, signed_up):
    session, body = signed_up
    employee_num = new_employee_num()

    response = session.post(
        f"{base_url}/users",
        json={
            "employee_num": employee_num,
            "last_name": "田中",
            "first_name": "太郎",
            "phs_number": "1234",
        },
    )

    assert response.status_code == 201
    assert original_user_fields(response.json()) == {
        "email": body["email"],
        "employee_num": employee_num,
        "first_name": "太郎",
        "id": body["user_id"],
        "is_admin": False,
        "last_name": "田中",
        "name": "田中 太郎",
        "organization_id": None,
        "organization_name": None,
        "phs_number": "1234",
    }


def test_正常系_PHS番号なしでもユーザー情報を登録できる(base_url, signed_up):
    session, _ = signed_up

    response = session.post(
        f"{base_url}/users",
        json={"employee_num": new_employee_num(), "last_name": "田中", "first_name": "太郎"},
    )

    assert response.status_code == 201
    assert response.json()["phs_number"] is None


def test_異常系_登録済みの社員番号ではユーザー情報を登録できない(base_url, signed_up, named_user):
    session, _ = signed_up
    _, used_employee_num = named_user

    response = session.post(
        f"{base_url}/users",
        json={"employee_num": used_employee_num, "last_name": "田中", "first_name": "太郎"},
    )

    assert response.status_code == 409
    assert response.json() == {"detail": MSG_DUP_EMPLOYEE}


@pytest.mark.parametrize(
    "overrides, expected_detail",
    [
        (
            {"employee_num": "1" * 12},
            [{"msg": "11文字以内で入力してください。", "name": "employee_num", "type": "string_too_long"}],
        ),
        (
            {"last_name": "", "first_name": ""},
            [
                {"msg": "1文字以上で入力してください。", "name": "last_name", "type": "string_too_short"},
                {"msg": "1文字以上で入力してください。", "name": "first_name", "type": "string_too_short"},
            ],
        ),
        (
            {"last_name": "a" * 51, "first_name": "a" * 51},
            [
                {"msg": "50文字以内で入力してください。", "name": "last_name", "type": "string_too_long"},
                {"msg": "50文字以内で入力してください。", "name": "first_name", "type": "string_too_long"},
            ],
        ),
        (
            {"phs_number": "12345"},
            [{"msg": "4文字以内で入力してください。", "name": "phs_number", "type": "string_too_long"}],
        ),
        (
            {"phs_number": "123"},
            [{"msg": "4文字以上で入力してください。", "name": "phs_number", "type": "string_too_short"}],
        ),
    ],
    ids=["社員番号12桁", "氏名が空", "氏名51文字", "PHS5桁", "PHS3桁"],
)
def test_異常系_不正な入力値ではユーザー情報を登録できない(
    base_url, signed_up, overrides, expected_detail
):
    session, _ = signed_up
    body = {
        "employee_num": new_employee_num(),
        "last_name": "田中",
        "first_name": "太郎",
        "phs_number": "1234",
        **overrides,
    }

    response = session.post(f"{base_url}/users", json=body)

    assert response.status_code == 400
    assert response.json() == {"detail": expected_detail}


# ---- ユーザー情報が未登録・登録済みのとき -----------------------------------


def test_異常系_ユーザー情報が未登録のユーザーの詳細は404(base_url, signed_up):
    _, body = signed_up

    response = requests.get(f"{base_url}/users/{body['user_id']}")

    assert response.status_code == 404
    assert response.json() == {"detail": MSG_NO_USER}


def test_異常系_ユーザー情報が未登録だと更新できない(base_url, signed_up):
    session, _ = signed_up

    response = session.patch(
        f"{base_url}/users",
        json={"employee_num": new_employee_num(), "last_name": "田中", "first_name": "太郎"},
    )

    assert response.status_code == 404
    assert response.json() == {"detail": MSG_NO_USER}


def test_異常系_ユーザー情報は二度登録できない(base_url, user1):
    response = user1.session.post(
        f"{base_url}/users",
        json={"employee_num": new_employee_num(), "last_name": "田中", "first_name": "太郎"},
    )

    assert response.status_code == 409
    assert response.json() == {"detail": "[UUI002] ユーザ情報は既に登録されています。"}


def test_異常系_未サインインではユーザー情報を登録できない(base_url, anonymous):
    response = anonymous.post(
        f"{base_url}/users",
        json={"employee_num": new_employee_num(), "last_name": "田中", "first_name": "太郎"},
    )

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}
