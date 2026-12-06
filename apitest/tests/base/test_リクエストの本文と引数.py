"""リクエストの本文とパスの引数の読み方（FastAPI・pydantic の規則）の検証。

POST の本文が JSON として読めないと 500 になる（リクエストを記録する処理が失敗する）ため、
JSON の読み込みの誤りは PATCH で確かめる。
"""

import json

import pytest
import requests


def test_本文がないと422(base_url, admin):
    response = admin.session.post(f"{base_url}/organizations")

    assert response.status_code == 422
    assert response.json() == {
        "detail": [{"type": "missing", "loc": ["body"], "msg": "Field required", "input": None}]
    }


def test_本文がnullでも本文がないとみなす(base_url, admin):
    response = admin.session.post(
        f"{base_url}/organizations", data="null", headers={"Content-Type": "application/json"}
    )

    assert response.status_code == 422
    assert response.json()["detail"][0]["loc"] == ["body"]
    assert response.json()["detail"][0]["type"] == "missing"


def test_項目がすべて任意でも本文は必要(base_url, user1, api):
    su = api.create_system_user(user1)

    response = user1.session.post(f"{base_url}/v2/system-users/{su['id']}/access-keys")

    assert response.status_code == 422
    assert response.json() == {
        "detail": [{"type": "missing", "loc": ["body"], "msg": "Field required", "input": None}]
    }


@pytest.mark.parametrize(
    "body, position, error",
    [
        ("abc", 0, "Expecting value"),
        ('{"password": ', 13, "Expecting value"),
        ("{'password': 'a'}", 1, "Expecting property name enclosed in double quotes"),
        ('{"password": "a" "b"}', 17, "Expecting ',' delimiter"),
        ('{"password": "a}', 13, "Unterminated string starting at"),
        ('{"password": "a"} x', 18, "Extra data"),
    ],
)
def test_壊れたJSONは位置と理由を返す(base_url, user1, body, position, error):
    response = user1.session.patch(
        f"{base_url}/auth/password", data=body, headers={"Content-Type": "application/json"}
    )

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "json_invalid",
                "loc": ["body", position],
                "msg": "JSON decode error",
                "input": {},
                "ctx": {"error": error},
            }
        ]
    }


def test_本文の読み込みの誤りはサインインの確認より先(base_url, anonymous):
    response = anonymous.patch(
        f"{base_url}/auth/password", data="abc", headers={"Content-Type": "application/json"}
    )

    assert response.status_code == 422
    assert response.json()["detail"][0]["type"] == "json_invalid"


def test_文字として読めない本文は400(base_url, user1):
    response = user1.session.patch(
        f"{base_url}/auth/password", data=b"\xff{", headers={"Content-Type": "application/json"}
    )

    assert response.status_code == 400
    assert response.json() == {"detail": "There was an error parsing the body"}


def test_JSONでないContentTypeの本文は文字列として扱う(base_url, user1):
    body = '{"password": "a", "new_password": "b"}'
    response = user1.session.patch(
        f"{base_url}/auth/password", data=body, headers={"Content-Type": "text/plain"}
    )

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "model_attributes_type",
                "loc": ["body"],
                "msg": "Input should be a valid dictionary or object to extract fields from",
                "input": body,
            }
        ]
    }


def test_オブジェクトでない本文は値をそのまま返す(base_url, user1):
    response = user1.session.patch(f"{base_url}/auth/password", json=["a", 1.0, 2])

    assert response.status_code == 422
    assert response.json()["detail"][0]["type"] == "model_attributes_type"
    assert response.json()["detail"][0]["input"] == ["a", 1.0, 2]


def test_項目の誤りには送った本文を順番どおりに返す(base_url, anonymous):
    response = anonymous.post(
        f"{base_url}/auth/sign-in",
        data='{"z": 1, "email": "a@example.com"}',
        headers={"Content-Type": "application/json"},
    )

    assert response.status_code == 422
    [problem] = response.json()["detail"]
    assert problem["type"] == "missing"
    assert problem["loc"] == ["body", "password"]
    # キーの順番も送ったとおり
    detail = json.loads(response.text, object_pairs_hook=lambda pairs: pairs)
    problem_pairs = dict(detail[0][1][0])
    assert problem_pairs["input"] == [("z", 1), ("email", "a@example.com")]


@pytest.mark.parametrize("raw", ["1", "1.0", "%201%20", "+1", "01"])
def test_パスの整数は緩く読む(base_url, raw):
    response = requests.get(f"{base_url}/users/{raw}")

    assert response.status_code == 200
    assert response.json()["id"] == 1


def test_パスの整数の区切りの下線と大きな値(base_url):
    # 1_0 は 10 と同じ
    a, b = requests.get(f"{base_url}/users/1_0"), requests.get(f"{base_url}/users/10")
    assert (a.status_code, a.json()) == (b.status_code, b.json())
    # 範囲を超える値も整数として読み、存在しない ID として扱う
    response = requests.get(f"{base_url}/users/99999999999999999999")
    assert response.status_code == 404
    assert response.json() == {"detail": "[UAU013] 指定されたユーザは存在しません。"}


@pytest.mark.parametrize("raw", ["1.5", "1__0", "0x1", "1e3", "abc"])
def test_整数として読めないパスは422(base_url, raw):
    response = requests.get(f"{base_url}/users/{raw}")

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "int_parsing",
                "loc": ["path", "id"],
                "msg": "Input should be a valid integer, unable to parse string as an integer",
                "input": raw,
            }
        ]
    }


@pytest.mark.parametrize(
    "user_id, expected_type",
    [(1.5, "int_from_float"), ("abc", "int_parsing"), (None, "int_type"), ([1], "int_type")],
)
def test_本文の整数の誤り(base_url, admin, api, user_id, expected_type):
    org = api.create_organization(admin)

    response = admin.session.post(
        f"{base_url}/organizations/{org['id']}/members", json={"user_id": user_id}
    )

    assert response.status_code == 422
    assert response.json()["detail"][0]["type"] == expected_type
    assert response.json()["detail"][0]["loc"] == ["body", "user_id"]
