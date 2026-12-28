"""Of the frameworks whose servers make the pages themselves."""

import os
from urllib.parse import parse_qs, urlsplit

import pytest
from conftest import SAMPLE

pytestmark = pytest.mark.skipif(SAMPLE not in ("flask", "dash"), reason="its pages come from elsewhere")

PAGE = {"Accept": "text/html,application/xhtml+xml,*/*;q=0.8"}


def test_who_opens_a_page_signs_in_and_comes_back(browser, sample):
    res = browser.get("/orders?name=%E6%B3%A8%E6%96%87&page=2", headers=PAGE)

    assert res.status_code in (302, 303)
    url = urlsplit(res.headers["Location"])
    assert f"{url.scheme}://{url.netloc}{url.path}" == f"{sample.url}/auth/sign-in"
    return_to = parse_qs(url.query)["return_to"][0]
    assert return_to == "/orders?name=%E6%B3%A8%E6%96%87&page=2"
    assert browser.sign_in(return_to).headers["Location"] == f"{sample.url}{return_to}"
    assert browser.get(return_to, headers=PAGE).status_code == 200


def test_a_form_is_not_sent_to_sign_in(browser, sample):
    """What the person wrote would be lost on the way, and the app would not know."""
    res = browser.session.post(
        f"{sample.url}/orders", headers={**PAGE, "Origin": sample.url}, allow_redirects=False
    )
    assert res.status_code == 401


def test_a_form_signs_out(browser, sample):
    browser.sign_in()

    res = browser.session.post(
        f"{sample.url}/auth/sign-out", headers={**PAGE, "Origin": sample.url}, allow_redirects=False
    )

    assert res.status_code in (302, 303)
    assert browser.visit_the_auth_app(res.headers["Location"]) == f"{sample.url}/"
    assert browser.get("/orders").status_code == 401


@pytest.mark.skipif(SAMPLE != "dash", reason="only Dash")
def test_a_callback_leads_to_sign_in(sample, gate, user):
    from playwright.sync_api import sync_playwright

    def cookie(name):
        return {"name": name, "value": user.session.cookies[name], "url": gate.url}

    with sync_playwright() as playwright:
        chromium = playwright.chromium.launch(executable_path=os.environ.get("CHROMIUM"))
        context = chromium.new_context()
        context.add_cookies([cookie(name) for name in user.session.cookies.keys()])
        page = context.new_page()
        page.set_default_timeout(15000)

        page.goto(f"{sample.url}/?page=2")
        page.get_by_role("button", name="許可する").click()
        page.get_by_text("試験 太郎").wait_for()
        page.get_by_role("button", name="注文する").click()
        page.get_by_text(f"{user.id} が 1 回注文した").wait_for()

        sample.sessions.clear()
        with page.expect_navigation(url=f"{sample.url}/?page=2"):  # still signed in to the auth app
            page.get_by_role("button", name="注文する").click()
        page.get_by_role("button", name="注文する").click()
        page.get_by_text(f"{user.id} が 1 回注文した").wait_for()

        page.get_by_role("button", name="サインアウト").click()
        page.locator("input[type=password]").wait_for()
        chromium.close()
