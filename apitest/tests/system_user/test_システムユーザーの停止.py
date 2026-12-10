"""PATCH /api/v2/system-users/{id}/active/{is_active}: システムユーザーを止める・動かす（ADR-013、1.2.0 から）。"""

import pytest
import requests


def _set_active(session, base_url_v2, sysuser_id, flag):
    return session.patch(f"{base_url_v2}/system-users/{sysuser_id}/active/{flag}")


def _issue(base_url_v2, access_key):
    return requests.post(
        f"{base_url_v2}/tokens",
        json={"grant_type": "access_key"},
        headers={"Authorization": f"Basic {access_key}"},
    )


@pytest.mark.parametrize("actor", ["admin", "user1"])
def test_正常系_止めるとトークンを取れず動かすとまた取れる(request, base_url_v2, sysuser1, actor):
    session = request.getfixturevalue(actor).session
    access_key = sysuser1.key_active["access_key"]

    stopped = _set_active(session, base_url_v2, sysuser1.id, 0)

    assert stopped.status_code == 200
    assert stopped.json()["is_active"] is False
    refused = _issue(base_url_v2, access_key)
    assert refused.status_code == 400
    assert refused.json() == {"detail": "[UTK502] トークンを生成する対象のシステムユーザが見つかりません。"}

    started = _set_active(session, base_url_v2, sysuser1.id, 1)

    assert started.status_code == 200
    assert started.json()["is_active"] is True
    assert _issue(base_url_v2, access_key).status_code == 201


def test_正常系_止めたシステムユーザーは既定の一覧に出ない(base_url_v2, user1, sysuser1):
    _set_active(user1.session, base_url_v2, sysuser1.id, 0)

    def listed(**params):
        res = user1.session.get(f"{base_url_v2}/system-users", params={"owner_id": user1.id, **params})
        return {d["id"] for d in res.json()["system_users"]}

    assert sysuser1.id not in listed()
    assert sysuser1.id in listed(is_active="false")


def test_正常系_止めたシステムユーザーは一時トークンも発行できない(base_url_v2, user1, sysuser1):
    url = f"{base_url_v2}/temporary-tokens"
    headers = {"Authorization": f"Basic {sysuser1.key_active['access_key']}"}
    _set_active(user1.session, base_url_v2, sysuser1.id, 0)

    response = requests.post(url, headers=headers)

    assert response.status_code == 400
    assert response.json() == {"detail": "[UTK502] トークンを生成する対象のシステムユーザが見つかりません。"}
    _set_active(user1.session, base_url_v2, sysuser1.id, 1)
    assert requests.post(url, headers=headers).status_code == 201


def test_異常系_管理者でない一般ユーザーは止められない(base_url_v2, user2, sysuser1):
    response = _set_active(user2.session, base_url_v2, sysuser1.id, 0)

    assert response.status_code == 403
    assert response.json() == {"detail": "[USU309] システムユーザの更新は許可されていません。"}


def test_異常系_存在しないシステムユーザーは止められない(base_url_v2, admin):
    response = _set_active(admin.session, base_url_v2, "sysuser-99999999", 0)

    assert response.status_code == 404
    assert response.json() == {"detail": "[USU004] 指定されたIDのシステムユーザは存在しません。"}


def test_異常系_未サインインでは止められない(base_url_v2, anonymous, sysuser1):
    response = _set_active(anonymous, base_url_v2, sysuser1.id, 0)

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


@pytest.mark.parametrize("raw", ["2", "-1", "abc"])
def test_異常系_0と1以外の指定は422(base_url_v2, user1, sysuser1, raw):
    response = _set_active(user1.session, base_url_v2, sysuser1.id, raw)

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "literal_error",
                "loc": ["path", "is_active"],
                "msg": "Input should be 0 or 1",
                "input": raw,
                "ctx": {"expected": "0 or 1"},
            }
        ]
    }
