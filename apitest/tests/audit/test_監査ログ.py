"""監査ログの API（1.2.0 から）。/api/audit-events はやめる予定で、同じものを /api/v3/audit-events（ADR-018）で返す。"""

import csv
import io

import pytest
import requests

PROBLEM_JSON = "application/problem+json"


@pytest.fixture
def v3_url(stack):
    return f"{stack.api_url}/api/v3"


def _fail_sign_in(base_url, email, times, user_agent="python-requests"):
    for _ in range(times):
        requests.post(
            f"{base_url}/auth/sign-in",
            json={"email": email, "password": "wrong-password"},
            headers={"User-Agent": user_agent},
        )


def _sign_in_failures(user):
    return {"action": "auth:sign_in", "result": "failure", "target_type": "users", "target_id": user.id}


def _problem(response, status, code):
    assert response.status_code == status
    assert response.headers["content-type"] == PROBLEM_JSON
    body = response.json()
    assert body["type"] == "about:blank"
    assert body["status"] == status
    assert body["code"] == code
    assert body["request_id"]
    return body


# ---- /api/audit-events（やめる予定） -----------------------------------------


def test_正常系_操作が記録され絞り込める(api, base_url, admin):
    created = api.create_user(admin)

    response = admin.session.get(
        f"{base_url}/audit-events",
        params={"action": "users:create", "target_type": "users", "target_id": created["user_id"]},
    )

    assert response.status_code == 200
    [event] = response.json()["events"]
    assert event["action"] == "users:create"
    assert event["result"] == "success"
    assert (event["actor_type"], event["actor_id"], event["actor_email"]) == ("user", str(admin.id), admin.email)
    assert (event["target_id"], event["target_email"]) == (str(created["user_id"]), created["email"])
    assert response.json()["next_before_id"] is None


def test_正常系_やめる予定であることをヘッダーで示す(base_url, admin):
    for path, successor in [("audit-events", "/api/v3/audit-events"), ("audit-events/export", "/api/v3/audit-events/export")]:
        response = admin.session.get(f"{base_url}/{path}", params={"action": "users:create"})

        assert response.status_code == 200, path
        assert response.headers["deprecation"].startswith("@"), path
        assert response.headers["link"] == f'<{successor}>; rel="successor-version"', path


def test_正常系_100件ずつ新しい順にページ送りできる(base_url, admin, user1):
    _fail_sign_in(base_url, user1.email, 101)
    query = _sign_in_failures(user1)

    first = admin.session.get(f"{base_url}/audit-events", params=query).json()
    second = admin.session.get(
        f"{base_url}/audit-events", params={**query, "before_id": first["next_before_id"]}
    ).json()

    assert len(first["events"]) == 100
    assert first["next_before_id"] is not None
    assert len(second["events"]) == 1
    assert second["next_before_id"] is None
    ids = [e["id"] for e in first["events"] + second["events"]]
    assert ids == sorted(ids, reverse=True)
    assert len(set(ids)) == 101


def test_異常系_一般ユーザーは監査ログを見られず書き出せない(base_url, user1):
    listed = user1.session.get(f"{base_url}/audit-events")
    exported = user1.session.get(f"{base_url}/audit-events/export")

    assert listed.status_code == 403
    assert listed.json() == {"detail": "[UAL001] 監査ログの閲覧が許可されていません。"}
    assert exported.status_code == 403
    assert exported.json() == {"detail": "[UAL002] 監査ログの書き出しが許可されていません。"}


@pytest.mark.parametrize("path", ["audit-events", "audit-events/export"])
def test_異常系_未サインインでは監査ログを扱えない(base_url, anonymous, path):
    response = anonymous.get(f"{base_url}/{path}")

    assert response.status_code == 401
    assert response.json() == {"detail": "[UTK102] トークンがありません。"}


def test_異常系_期間の終わりが始まりより前なら400(base_url, admin):
    response = admin.session.get(
        f"{base_url}/audit-events",
        params={"from": "2026-12-02T00:00:00+09:00", "to": "2026-12-01T00:00:00+09:00"},
    )

    assert response.status_code == 400
    assert response.json() == {"detail": "[UAL003] 期間の終わりは、始まりより後にしてください。"}


def test_異常系_日時の形が不正なら422(base_url, admin):
    response = admin.session.get(f"{base_url}/audit-events", params={"from": "yesterday"})

    assert response.status_code == 422
    assert response.json() == {
        "detail": [
            {
                "type": "datetime_parsing",
                "loc": ["query", "from"],
                "msg": "Input should be a valid datetime (RFC 3339)",
                "input": "yesterday",
            }
        ]
    }


def test_正常系_CSVに書き出せ式になる値は無害にする(base_url, admin, user1):
    _fail_sign_in(base_url, user1.email, 1, user_agent="=HYPERLINK(\"http://evil.example\")")

    response = admin.session.get(f"{base_url}/audit-events/export", params=_sign_in_failures(user1))

    assert response.status_code == 200
    assert response.headers["content-type"] == "text/csv; charset=utf-8"
    assert response.headers["content-disposition"].startswith('attachment; filename="audit-events-')
    text = response.content.decode("utf-8")
    assert text.startswith("﻿")
    rows = list(csv.DictReader(io.StringIO(text.lstrip("﻿"))))
    [row] = rows
    assert row["action"] == "auth:sign_in"
    assert row["target_id"] == str(user1.id)
    assert row["user_agent"] == "'=HYPERLINK(\"http://evil.example\")"
    assert row["occurred_at"].endswith("+09:00")


def test_正常系_書き出したことが記録される(base_url, admin, user1):
    _fail_sign_in(base_url, user1.email, 2)
    query = _sign_in_failures(user1)
    admin.session.get(f"{base_url}/audit-events/export", params=query)

    events = admin.session.get(
        f"{base_url}/audit-events", params={"action": "audit_events:export", "actor_id": admin.id}
    ).json()["events"]

    assert any(
        e["details"].get("target_id") == str(user1.id) and e["details"].get("count") == 2 for e in events
    ), events[:3]


# ---- /api/v3/audit-events ----------------------------------------------------


def test_正常系_v3でも同じ記録を返しcursorでページ送りできる(base_url, v3_url, admin, user1):
    _fail_sign_in(base_url, user1.email, 101)
    query = _sign_in_failures(user1)

    first = admin.session.get(f"{v3_url}/audit-events", params=query)
    second = admin.session.get(
        f"{v3_url}/audit-events", params={**query, "cursor": first.json()["next_cursor"]}
    )
    legacy = admin.session.get(f"{base_url}/audit-events", params=query).json()["events"]

    assert first.status_code == 200
    assert "deprecation" not in first.headers
    assert first.json()["items"] == legacy
    assert first.json()["next_cursor"] is not None
    assert len(second.json()["items"]) == 1
    assert second.json()["next_cursor"] is None


def test_正常系_v3でもCSVに書き出せる(base_url, v3_url, admin, user1):
    _fail_sign_in(base_url, user1.email, 1)
    query = _sign_in_failures(user1)

    response = admin.session.get(f"{v3_url}/audit-events/export", params=query)
    legacy = admin.session.get(f"{base_url}/audit-events/export", params=query)

    assert response.status_code == 200
    assert response.headers["content-type"] == "text/csv; charset=utf-8"
    assert "deprecation" not in response.headers
    assert response.content == legacy.content


def test_異常系_v3の権限と未サインインのエラーはproblem_json(v3_url, user1, anonymous):
    body = _problem(user1.session.get(f"{v3_url}/audit-events"), 403, "UAL001")
    assert body["title"] == "Forbidden"
    assert body["detail"] == "監査ログの閲覧が許可されていません。"
    _problem(user1.session.get(f"{v3_url}/audit-events/export"), 403, "UAL002")
    body = _problem(anonymous.get(f"{v3_url}/audit-events"), 401, "UTK102")
    assert body["title"] == "Unauthorized"


def test_異常系_v3の入力の誤りはすべての項目をまとめて返す(v3_url, admin):
    response = admin.session.get(f"{v3_url}/audit-events", params={"from": "yesterday", "result": "nope"})

    body = _problem(response, 400, "UCM001")
    assert body["detail"] == "入力に誤りがあります。"
    assert [(e["in"], e["field"], e["code"]) for e in body["errors"]] == [
        ("query", "from", "invalid_format"),
        ("query", "result", "not_one_of"),
    ]
    assert all(e["message"] for e in body["errors"])


def test_異常系_v3でも期間の終わりが始まりより前なら400(v3_url, admin):
    response = admin.session.get(
        f"{v3_url}/audit-events",
        params={"from": "2026-12-02T00:00:00+09:00", "to": "2026-12-01T00:00:00+09:00"},
    )

    _problem(response, 400, "UAL003")


# ---- /api/v3 の共通の応答 ---------------------------------------------------


def test_正常系_v3の仕様書を返す(v3_url):
    response = requests.get(f"{v3_url}/openapi.json")

    assert response.status_code == 200
    spec = response.json()
    assert spec["openapi"].startswith("3.1")
    assert {"/audit-events", "/audit-events/export"} <= set(spec["paths"])


def test_異常系_v3にないパスとメソッドはproblem_json(v3_url):
    _problem(requests.get(f"{v3_url}/no-such-endpoint"), 404, "UCM002")
    response = requests.post(f"{v3_url}/audit-events")
    _problem(response, 405, "UCM003")
    assert response.headers["allow"] == "GET"
