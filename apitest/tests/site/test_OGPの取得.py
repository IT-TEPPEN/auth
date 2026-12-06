"""GET /api/ogp は、登録済みのサイトの OGP を API サーバーが取得して返す。

外部サイトの代わりに、同じネットワーク上の偽サイト（support/fake_site.py）を使う。
"""

import pytest
import requests

from support.api import unique
from support.fake_site import OGP

@pytest.fixture
def registered_url(api, admin, fake_site):
    """偽サイト上の、OGP を返す URL をサイトとして登録したもの。"""
    return api.create_site(admin, url=f"{fake_site.internal_url}/ok/{unique('page')}")["url"]


def test_正常系_登録済みサイトのOGPを取得できる(base_url, user1, registered_url):
    response = user1.session.get(f"{base_url}/ogp", params={"url": registered_url})

    assert response.status_code == 200
    assert response.json() == {"open_graph": OGP}


def test_異常系_登録済みサイトがエラーを返すと404(api, base_url, admin, user1, fake_site):
    url = api.create_site(admin, url=f"{fake_site.internal_url}/missing/{unique('page')}")["url"]

    response = user1.session.get(f"{base_url}/ogp", params={"url": url})

    assert response.status_code == 404
    assert response.json() == {"detail": "[USI005] 指定URLへのリクエストが正常に終了しませんでした。"}


def test_異常系_登録済みサイトに接続できないと404(api, base_url, admin, user1):
    url = api.create_site(admin, url=f"http://{unique('no-such-host')}.invalid/")["url"]

    response = user1.session.get(f"{base_url}/ogp", params={"url": url})

    assert response.status_code == 404
    assert response.json() == {"detail": "[USI005] 指定URLへのリクエストが正常に終了しませんでした。"}


def test_異常系_登録されていないURLは取得できない(base_url, user1, fake_site):
    response = user1.session.get(
        f"{base_url}/ogp", params={"url": f"{fake_site.internal_url}/ok/{unique('page')}"}
    )

    assert response.status_code == 400
    assert response.json() == {"detail": "[USI006] 登録されていないサイトのOGPは取得できません。"}


def test_異常系_未サインインではOGPを取得できない(base_url, registered_url):
    response = requests.get(f"{base_url}/ogp", params={"url": registered_url})

    assert response.status_code == 401
    assert "[UTK102]" in response.json()["detail"]


def test_異常系_urlを指定しないと422(base_url, user1):
    response = user1.session.get(f"{base_url}/ogp")

    assert response.status_code == 422
    detail = response.json()["detail"]
    assert detail[0]["loc"] == ["query", "url"]
    assert detail[0]["type"] == "missing"
