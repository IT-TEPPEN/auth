import hashlib
from concurrent.futures import ThreadPoolExecutor
from http.cookies import SimpleCookie
from threading import Barrier
from urllib.parse import unquote

import pytest
import requests
from conftest import CHECK_AFTER_SECONDS, Browser
from support.api import unique

DAY = 24 * 3600


def test_signs_a_person_in(browser, sample, user):
    assert browser.get("/auth/me").status_code == 401
    assert browser.get("/orders").status_code == 401

    res = browser.sign_in("/orders?page=2#total")

    assert res.status_code in (302, 303), res.text
    assert res.headers["Location"] == f"{sample.url}/orders?page=2#total"
    assert browser.get("/orders").json() == {"user_id": user.id}
    me = browser.get("/auth/me")
    assert me.headers["Cache-Control"] == "no-store"
    assert {**me.json(), "employee_num": None} == {
        "id": user.id,
        "email": user.email,
        "name": "試験 太郎",
        "last_name": "試験",
        "first_name": "太郎",
        "employee_num": None,
        "phs_number": "1234",
        "organizations": [],
    }


def test_gives_the_browser_only_a_cookie_that_pages_cannot_read(browser, sample):
    res = browser.sign_in()

    cookies = [cookie for header in res.raw.headers.getlist("Set-Cookie") for cookie in SimpleCookie(header).values()]
    keys = {hashlib.sha256(cookie.value.encode()).hexdigest() for cookie in cookies}
    assert set(sample.sessions.read_all()) <= keys and sample.sessions.read_all()
    for cookie in cookies:
        assert cookie["httponly"] and cookie["samesite"].lower() == "lax" and cookie["path"] == "/", cookie


def test_cookies_of_an_https_app_stay_on_https_and_on_its_host(run_sample, gate, user):
    app_url = "https://sample.example.com"
    with run_sample(app_url) as sample:
        browser = Browser(sample, gate, user)
        started = browser.get("/auth/sign-in")
        back = browser.visit_the_auth_app(started.headers["Location"])
        assert back.startswith(f"{app_url}/auth/callback?")
        # The test reaches the app without the https of its proxy, so it carries the cookies itself.
        asked = SimpleCookie(started.headers["Set-Cookie"])
        res = requests.get(
            back.replace(app_url, sample.url),
            headers={"Cookie": "; ".join(f"{name}={cookie.value}" for name, cookie in asked.items())},
            allow_redirects=False,
        )

        assert res.headers["Location"] == f"{app_url}/"
        for header in [started.headers["Set-Cookie"], *res.raw.headers.getlist("Set-Cookie")]:
            for name, cookie in SimpleCookie(header).items():
                assert name.startswith("__Host-") and cookie["secure"] and not cookie["domain"], header


@pytest.mark.parametrize(
    "return_to", ["https://evil.example.com/", "//evil.example.com/", "/\\evil.example.com/", "/\t/evil.example.com/", "x"]
)
def test_does_not_lead_to_another_site(browser, sample, return_to):
    assert browser.sign_in(return_to).headers["Location"] == f"{sample.url}/"


def test_comes_back_to_a_path_in_any_language(browser, sample):
    location = browser.sign_in("/注文?名=1").headers["Location"]

    assert unquote(location.encode("latin-1").decode()) == f"{sample.url}/注文?名=1"


def test_two_tabs_sign_in_at_the_same_time(browser):
    first, second = browser.ask_to_sign_in("/first"), browser.ask_to_sign_in("/second")

    for back, path in ((first, "/first"), (second, "/second")):
        assert browser.session.get(back, allow_redirects=False).headers["Location"].endswith(path)
    assert browser.get("/orders").status_code == 200


def test_only_the_browser_that_asked_comes_back(browser, sample):
    res = requests.get(browser.ask_to_sign_in(), allow_redirects=False)

    assert res.status_code == 400
    assert sample.sessions.read_all() == {}


def test_says_when_the_person_refuses(browser, sample):
    res = browser.session.get(browser.ask_to_sign_in(decision="refuse"), allow_redirects=False)

    assert res.status_code == 400
    assert "/auth/sign-in?" in res.text
    assert sample.sessions.read_all() == {}


@pytest.mark.parametrize(
    "wrong",
    [
        pytest.param(lambda now, before: before["id_token"], id="of another sign-in"),
        pytest.param(lambda now, before: now["access_token"], id="access token"),
        pytest.param(
            lambda now, before: ".".join([*now["id_token"].split(".")[:2], before["id_token"].split(".")[2]]),
            id="signature of another token",
        ),
    ],
)
def test_signs_nobody_in_with_a_wrong_id_token(browser, sample, gate, wrong):
    browser.sign_in()
    sample.sessions.clear()
    before = gate.tokens[-1]
    gate.change_tokens = lambda now: {**now, "id_token": wrong(now, before)}

    assert browser.sign_in().status_code == 400
    assert sample.sessions.read_all() == {}


@pytest.mark.parametrize("path", ["/orders", "/auth/sign-out"])
@pytest.mark.parametrize("origin", [None, "null", "http://evil.example.com"])
def test_a_page_of_another_site_cannot_write(browser, path, origin):
    browser.sign_in()

    assert browser.post(path, origin).status_code == 403
    assert browser.get("/orders").status_code == 200


def test_a_page_of_the_app_writes(browser, sample, user):
    browser.sign_in()

    assert browser.post("/orders", sample.url).json() == {"user_id": user.id}


def test_asks_every_five_minutes_who_the_person_is(browser, sample, gate, api, admin, user):
    browser.sign_in()
    organization = api.create_organization(admin, name=unique("org"))
    api.assign_member(admin, organization["id"], user.id)

    sample.sessions.let_pass(CHECK_AFTER_SECONDS - 60)
    assert browser.get("/auth/me").json()["organizations"] == []
    assert gate.refreshes == 0

    sample.sessions.let_pass(60)
    for _ in range(2):
        belongs_to = browser.get("/auth/me").json()["organizations"]
        assert [(o["id"], o["name"], o["full_name"]) for o in belongs_to] == [
            (organization["id"], organization["name"], organization["name"])
        ]
    assert gate.refreshes == 1


def test_requests_at_the_same_time_ask_once(browser, sample, gate):
    browser.sign_in()
    cookies = browser.session.cookies.get_dict()
    together = Barrier(16)

    def order(url: str) -> int:
        together.wait(timeout=10)
        return requests.get(f"{url}/orders", cookies=cookies).status_code

    with ThreadPoolExecutor(together.parties) as pool:
        # Many times: the moment in which two requests can both begin to ask is short.
        for times in range(1, 31):
            sample.sessions.let_pass(CHECK_AFTER_SECONDS)
            assert list(pool.map(order, [sample.url, sample.other_url] * 8)) == [200] * 16
            assert gate.refreshes == times


def test_a_deactivated_person_is_out_within_five_minutes(browser, sample, api, admin, user):
    browser.sign_in()
    assert admin.session.patch(f"{api.base_url}/users/{user.id}/active/0").ok

    sample.sessions.let_pass(CHECK_AFTER_SECONDS)
    assert browser.get("/orders").status_code == 401
    assert sample.sessions.read_all() == {}


def test_goes_on_once_the_auth_app_answers_again(browser, sample, gate):
    browser.sign_in()
    sample.sessions.let_pass(CHECK_AFTER_SECONDS)

    gate.shut = True
    assert browser.get("/orders").status_code == 503
    gate.shut = False
    assert browser.get("/orders").status_code == 200


def test_uses_each_refresh_token_once_whatever_fails(run_sample, gate, user):
    """The auth app takes a token used again for a stolen one, and stops every sign-in of the person."""
    with run_sample() as sample:
        browser = Browser(sample, gate, user)
        browser.sign_in()

        sample.sessions.let_pass(CHECK_AFTER_SECONDS)
        gate.shut_path = "/oauth2/userinfo"
        assert browser.get("/orders").status_code == 503

        # The second process has not asked for the keys yet.
        gate.shut_path = "/.well-known/jwks.json"
        assert browser.session.get(f"{sample.other_url}/orders").status_code == 200

        sample.sessions.let_pass(CHECK_AFTER_SECONDS)
        assert browser.get("/orders").status_code == 200
        assert len(set(gate.refresh_tokens)) == len(gate.refresh_tokens) == 3


def test_takes_no_answer_about_another_person(browser, sample, gate):
    gate.other_person = "1"
    assert browser.sign_in().status_code == 400
    assert sample.sessions.read_all() == {}

    gate.other_person = None
    browser.sign_in()
    sample.sessions.let_pass(CHECK_AFTER_SECONDS)
    gate.other_person = "1"
    assert browser.get("/orders").status_code == 503


def test_the_person_leaves_while_the_app_asks_the_auth_app(browser, sample, gate):
    browser.sign_in()
    sample.sessions.let_pass(CHECK_AFTER_SECONDS)

    gate.slow_path = "/oauth2/token"
    with pytest.raises(requests.Timeout):
        browser.get("/orders", timeout=0.3)
    gate.slow_path = ""

    assert browser.get("/orders").status_code == 200
    sample.sessions.let_pass(CHECK_AFTER_SECONDS)
    assert browser.get("/orders").status_code == 200
    assert len(set(gate.refresh_tokens)) == len(gate.refresh_tokens) == 2


def test_ends_after_30_days(browser, sample, gate):
    browser.sign_in()

    sample.sessions.let_pass(30 * DAY)
    assert browser.get("/orders").status_code == 401
    assert gate.refreshes == 0


def test_signs_out_of_the_auth_app_too(browser, sample):
    browser.sign_in()
    cookies = browser.session.cookies.get_dict()

    res = browser.post("/auth/sign-out", sample.url)

    assert requests.get(f"{sample.url}/orders", cookies=cookies).status_code == 401
    assert browser.visit_the_auth_app(res.json()["next_url"]) == f"{sample.url}/"
    assert "/sign-in?" in browser.ask_to_sign_in()  # asks for the password again


def test_sign_out_leads_to_the_top_for_who_is_not_signed_in(browser, sample):
    assert browser.post("/auth/sign-out", sample.url).json() == {"next_url": f"{sample.url}/"}
