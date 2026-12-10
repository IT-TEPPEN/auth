import pytest

from support.api import unique


def _site_ids(session, base_url):
    res = session.get(f"{base_url}/sites")
    assert res.status_code == 200
    return {s["id"]: s["url"] for s in res.json()}


def test_正常系_管理者はサイトを追加できURLは正規化される(base_url, admin):
    host = f"{unique('site')}.example.com"

    response = admin.session.post(f"{base_url}/sites", json={"url": f"https://{host}"})

    assert response.status_code == 201
    created = response.json()
    assert created == {"id": created["id"], "url": f"https://{host}/"}
    assert _site_ids(admin.session, base_url)[created["id"]] == f"https://{host}/"


def test_正常系_パスやポートやクエリを含むURLもそのまま保存される(api, base_url, admin):
    url = "https://3.3.3.3:3000/top?query=3"

    created = api.create_site(admin, url=url)

    assert created["url"] == url


def test_正常系_一般ユーザーもサイト一覧を取得できる(api, base_url, admin, user1):
    created = api.create_site(admin)

    assert created["id"] in _site_ids(user1.session, base_url)


def test_異常系_未サインインではサイト一覧を取得できない(base_url, anonymous):
    response = anonymous.get(f"{base_url}/sites")

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_異常系_一般ユーザーはサイトを追加できない(base_url, user1):
    response = user1.session.post(f"{base_url}/sites", json={"url": "https://example4.com"})

    assert response.status_code == 403
    assert response.json() == {"detail": "[USI002] サイトの追加を許可されていません。"}


def test_異常系_未サインインではサイトを追加できない(base_url, anonymous):
    response = anonymous.post(f"{base_url}/sites", json={"url": "https://example4.com"})

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_正常系_管理者はサイトを削除できる(api, base_url, admin):
    keep = api.create_site(admin)
    remove = api.create_site(admin)

    response = admin.session.delete(f"{base_url}/sites/{remove['id']}")

    assert response.status_code == 204
    ids = _site_ids(admin.session, base_url)
    assert remove["id"] not in ids
    assert keep["id"] in ids


def test_異常系_一般ユーザーはサイトを削除できない(api, base_url, admin, user1):
    site = api.create_site(admin)

    response = user1.session.delete(f"{base_url}/sites/{site['id']}")

    assert response.status_code == 403
    assert response.json() == {"detail": "[USI003] サイトの削除を許可されていません。"}


def test_異常系_未サインインではサイトを削除できない(api, base_url, admin, anonymous):
    site = api.create_site(admin)

    response = anonymous.delete(f"{base_url}/sites/{site['id']}")

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_異常系_存在しないサイトは削除できない(base_url, admin):
    response = admin.session.delete(f"{base_url}/sites/99999999")

    assert response.status_code == 404
    assert response.json() == {"detail": "[USI004] 指定されたサイトが存在しません。"}


@pytest.mark.parametrize("url", ["not a url", "", "ftp://files.example.com"])
def test_異常系_URLとして正しくないとサイトを追加できない(base_url, admin, url):
    response = admin.session.post(f"{base_url}/sites", json={"url": url})

    assert response.status_code == 400
    assert response.json() == {
        "detail": [{"msg": "正しいURLを入力してください。", "name": "url", "type": "url_parsing"}]
    }


def test_仕様確認_同じURLのサイトを二重に登録できる(api, admin):
    """現状の動き（docs/follow-ups.md）。"""
    first = api.create_site(admin)

    second = api.create_site(admin, url=first["url"])

    assert second["id"] != first["id"]
    assert second["url"] == first["url"]
