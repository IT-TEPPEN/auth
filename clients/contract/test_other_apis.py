from typing import Dict
from urllib.parse import parse_qs, urlsplit

import jwt
from conftest import CHECK_AFTER_SECONDS, Browser, ok


def claims(token: str) -> Dict[str, object]:
    return jwt.decode(token, options={"verify_signature": False})


def test_gives_a_token_for_the_api_of_another_app(browser, sample, stock_api, user):
    assert browser.get("/stock-token").status_code == 401
    browser.sign_in()

    given = claims(ok(browser.get("/stock-token"))["token"])

    assert (given["aud"], given["sub"], given["client_id"]) == (stock_api["identifier"], str(user.id), sample.app_id)
    assert given["scope"] == "items:read"  # items:write, which the app asks for too, was not granted
    assert "organizations" in browser.get("/auth/me").json()


def test_uses_the_token_again_until_it_asks_who_the_person_is(browser, sample, gate, stock_api):
    browser.sign_in()
    token = ok(browser.get("/stock-token"))["token"]

    assert ok(browser.get("/stock-token"))["token"] == token
    assert gate.exchanged == [stock_api["identifier"]]

    sample.sessions.let_pass(CHECK_AFTER_SECONDS)
    assert ok(browser.get("/stock-token"))["token"] != token
    assert (gate.exchanged, gate.refreshes) == ([stock_api["identifier"]] * 2, 1)


def test_the_browser_gets_no_token(browser):
    res = browser.sign_in()

    assert "eyJ" not in str(res.headers) + res.text + browser.get("/auth/me").text


def test_says_when_the_app_may_not_use_the_api(run_sample, gate, user):
    with run_sample(may_read_stock=False) as sample:
        browser = Browser(sample, gate, user)
        browser.sign_in()

        assert browser.get("/stock-token").status_code == 403
        sample.sessions.let_pass(CHECK_AFTER_SECONDS)  # refreshes without the scopes that were left out
        assert browser.get("/orders").status_code == 200


def test_asks_to_sign_in_again_once_the_person_took_the_permission_back(browser, sample, gate, user):
    browser.sign_in()
    assert user.session.delete(f"{gate.url}/api/v3/authorized-apps/{sample.app_id}").ok

    assert browser.get("/stock-token").status_code == 401
    assert sample.sessions.read_all() == {}
    browser.sign_in()
    assert browser.get("/stock-token").status_code == 200


def test_a_wrong_access_token_does_not_sign_the_person_out(browser, sample, gate):
    browser.sign_in()
    sample.sessions.change(access_token="wrong")

    assert browser.get("/stock-token").status_code == 200
    assert gate.refreshes == 1


def test_asks_to_sign_in_again_when_the_app_needs_more_than_it_asked_for(browser, sample):
    browser.sign_in()
    sample.sessions.change(asked_for="openid profile email own-organization:read")

    assert browser.get("/orders").status_code == 401
    browser.sign_in()
    assert browser.get("/stock-token").status_code == 200


def test_goes_on_once_the_auth_app_gives_tokens_again(browser, sample, gate):
    browser.sign_in()

    gate.shut_path = "/oauth2/token"
    assert browser.get("/stock-token").status_code == 503
    gate.shut_path = ""
    assert browser.get("/stock-token").status_code == 200


def test_asks_for_the_api_when_signing_in(browser, gate, stock_api):
    asked = parse_qs(urlsplit(browser.get("/auth/sign-in").headers["Location"]).query)

    assert set(asked["resource"]) == {f"{gate.url}/api", stock_api["identifier"]}
    assert {"items:read", "items:write"} <= set(asked["scope"][0].split())
