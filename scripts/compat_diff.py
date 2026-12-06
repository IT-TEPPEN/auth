"""Send the same requests to the Python version and the Go version and compare the answers.

api-tester checks what each test expects; this script checks everything else: every endpoint with
valid and broken input (wrong types, missing body, broken JSON, path parameters, headers), the
framework's own answers (CORS, /docs, 404, 405, redirects, cookies) and the emails sent.

Random values (IDs, tokens, keys, times) are replaced with placeholders before comparing.
Differences listed in scripts/compat_known_differences.json are expected (the Go version fixes
a bug of the Python version, or cannot answer the same); any other difference fails, and so does
a listed one that no longer differs, so that the list stays true. Its added_user_fields are fields
the Go version adds to users on purpose; they are left out of the Go answers before comparing.

    API_TESTER_DIR=../authentication/api-tester PYTHON_IMAGE=iteppen/auth-back:0.0.18 \
    TARGET_IMAGE=auth-go:local python scripts/compat_diff.py

COMPAT_SYSTEM_USERS=0 skips the system user requests, for Python images older than 0.0.13.
COMPAT_MODE=cors runs only the CORS checks with CORS_ALLOWED_ORIGINS set (needs a Python image
built from s-v1's auth-api; 0.0.18 does not read that setting).
Needs api-tester's requirements and Docker. Writes compat-diff.json and compat-diff.md.
"""

import base64
import json
import os
import re
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
API_TESTER_DIR = Path(os.getenv("API_TESTER_DIR", ROOT.parent / "authentication" / "api-tester")).resolve()
PYTHON_IMAGE = os.getenv("PYTHON_IMAGE", "iteppen/auth-back:0.0.18")
TARGET_IMAGE = os.getenv("TARGET_IMAGE", "auth-go:local")
MODE = os.getenv("COMPAT_MODE", "full")
SYSTEM_USERS = os.getenv("COMPAT_SYSTEM_USERS", "1") != "0"
OUT_DIR = Path(os.getenv("COMPAT_OUT_DIR", "."))
KNOWN = ROOT / "scripts" / "compat_known_differences.json"
sys.path.insert(0, str(API_TESTER_DIR))

import requests  # noqa: E402
import support.stack as stack_mod  # noqa: E402
from support.stack import AuthStack  # noqa: E402

JWT_RE = re.compile(r"^eyJ[\w-]+\.[\w-]+\.[\w-]+$")
UUID_RE = re.compile(r"^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
DT_RE = re.compile(r"^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d")
SECRET_RES = [
    re.compile(r"^sysuser-[A-Za-z0-9]+$"),
    re.compile(r"^SYSUSER-ACCESS-KEY-"),
    re.compile(r"^TEMPORARY-TOKEN-"),
    re.compile(r"^(?=.*\d)(?=.*[a-z])(?=.*[A-Z])[A-Za-z0-9]{20,}$"),
    re.compile(r"^[A-Za-z0-9_-]{100,}$"),  # JWK n
]


class Normalizer:
    def __init__(self):
        self.seen = {}

    def ph(self, kind, v):
        key = (kind, v)
        if key not in self.seen:
            self.seen[key] = f"<{kind}{len([k for k in self.seen if k[0] == kind]) + 1}>"
        return self.seen[key]

    def jwt(self, tok):
        try:
            h, p, _ = tok.split(".")
            pad = lambda s: s + "=" * (-len(s) % 4)  # noqa: E731
            header = json.loads(base64.urlsafe_b64decode(pad(h)))
            payload = json.loads(base64.urlsafe_b64decode(pad(p)))
        except Exception:
            return self.ph("tok", tok)
        payload = {k: ("<time>" if k in ("iat", "exp", "dt_iat", "dt_exp") else v) for k, v in payload.items()}
        return {"jwt_header": sorted(header), "jwt": self.norm(payload)}

    def norm(self, v):
        if isinstance(v, dict):
            return {k: self.norm(x) for k, x in sorted(v.items())}
        if isinstance(v, list):
            return [self.norm(x) for x in v]
        if isinstance(v, str):
            if JWT_RE.match(v):
                return self.jwt(v)
            if UUID_RE.match(v):
                return self.ph("uuid", v)
            if DT_RE.match(v):
                return "<datetime " + re.sub(r"\d", "9", v) + ">"
            for i, r in enumerate(SECRET_RES):
                if r.match(v):
                    return self.ph(f"s{i}_", v)
        return v


class Recorder:
    def __init__(self, base):
        self.base = base
        self.records = []
        self.n = Normalizer()

    def req(self, label, session, method, path, body_ok=True, **kw):
        kw.setdefault("allow_redirects", False)
        kw.setdefault("timeout", 30)
        try:
            res = session.request(method, self.base + path, **kw)
        except requests.ConnectionError:
            # uvicorn may close a kept-alive connection after a 500; retry once on a new one.
            session.close()
            try:
                res = session.request(method, self.base + path, **kw)
            except Exception as e:  # noqa: BLE001
                self.records.append({"label": label, "error": type(e).__name__})
                return None
        try:
            if not body_ok:
                raise ValueError
            body = self.n.norm(res.json())
        except Exception:
            text = res.text
            body = {"text": text[:300]} if len(text) < 300 and body_ok else {"text_len": "long" if text else 0}
        headers = {}
        for k, v in res.headers.items():
            lk = k.lower()
            if lk.startswith("access-control") or lk in ("location", "content-type", "www-authenticate", "allow", "vary"):
                headers[lk] = v
        cookies = []
        for c in res.raw.headers.getlist("Set-Cookie") if hasattr(res.raw, "headers") else []:
            name, _, rest = c.partition("=")
            value, _, attrs = rest.partition(";")
            attrs = re.sub(r"expires=[^;]+", "expires=<date>", attrs)
            cookies.append({"name": name, "value": value if value in ("", '""') else "<value>", "attrs": attrs})
        self.records.append({
            "label": label, "status": res.status_code, "body": body,
            "headers": headers, "cookies": sorted(cookies, key=lambda c: c["name"]),
        })
        return res


counter = {"n": 0}


def uniq(prefix):
    counter["n"] += 1
    return f"{prefix}{counter['n']:05d}"


def scenario(r: Recorder, stack: AuthStack):
    s = stack.settings
    mb = stack.mailbox
    A = "/api"
    anon = requests.Session()

    def session():
        return requests.Session()

    def sign_in(email, password):
        sess = session()
        res = sess.post(r.base + A + "/auth/sign-in", json={"email": email, "password": password})
        assert res.status_code == 201, res.text
        return sess

    def link_code(email, subject):
        return mb.wait_for(email, subject).link_code()

    # ---- misc ----
    r.req("root", anon, "GET", "/")
    r.req("docs", anon, "GET", "/docs", body_ok=False)
    r.req("openapi", anon, "GET", "/openapi.json", body_ok=False)
    r.req("health", anon, "GET", A + "/health-check")
    r.req("unknown path", anon, "GET", A + "/nope")
    r.req("wrong method", anon, "PUT", A + "/auth/sign-in")
    r.req("trailing slash GET", anon, "GET", A + "/organizations/")
    r.req("trailing slash POST", anon, "POST", A + "/auth/sign-in/", json={})
    r.req("cors preflight", anon, "OPTIONS", A + "/auth/sign-in", headers={
        "Origin": "http://front.example", "Access-Control-Request-Method": "POST",
        "Access-Control-Request-Headers": "content-type"})
    r.req("cors simple", anon, "GET", A + "/health-check", headers={"Origin": "http://front.example"})
    r.req("cors simple with cookie", anon, "GET", A + "/health-check",
          headers={"Origin": "http://front.example", "Cookie": "a=b"})
    r.req("HEAD health", anon, "HEAD", A + "/health-check")

    admin = sign_in(s.admin_email, s.admin_password)
    r.req("admin status", admin, "GET", A + "/auth/sign-in")

    # ---- sign-up ----
    up = A + "/auth/sign-up"
    for label, kw in [
        ("empty body", {}),
        ("not json", {"data": "abc", "headers": {"Content-Type": "application/json"}}),
        ("json list", {"json": []}),
        ("json {}", {"json": {}}),
        ("only email", {"json": {"email": "a@example.com"}}),
        ("bad email", {"json": {"email": "bad", "password": "password1"}}),
        ("email null", {"json": {"email": None, "password": "password1"}}),
        ("password int", {"json": {"email": "x1@example.com", "password": 12345678}}),
        ("short password", {"json": {"email": "x2@example.com", "password": "a"}}),
        ("long password", {"json": {"email": "x3@example.com", "password": "a" * 51}}),
        ("bad email and short password", {"json": {"email": "bad", "password": "a"}}),
        ("email with spaces", {"json": {"email": " sp@example.com ", "password": "password1"}}),
        ("upper email", {"json": {"email": "UP@Example.com", "password": "password1"}}),
    ]:
        r.req("sign-up " + label, session(), "POST", up, **kw)
    su_email = uniq("su") + "@example.com"
    su = session()
    r.req("sign-up ok", su, "POST", up, json={"email": su_email, "password": "password1", "extra": 1})
    r.req("sign-up duplicate", session(), "POST", up, json={"email": su_email, "password": "password1"})
    r.req("signed-up status", su, "GET", A + "/auth/sign-in")

    # ---- email verification ----
    r.req("validate-code anon", anon, "POST", A + "/auth/validate-code")
    r.req("validate-code", su, "POST", A + "/auth/validate-code")
    code = None
    deadline = time.monotonic() + 10
    while code is None and time.monotonic() < deadline:
        for m in mb.messages_to(su_email):  # newest first
            found = re.search(r"\[(\d{6})\]", m.text)
            if found:
                code = found.group(1)
                break
        time.sleep(0.3)
    for label, body in [("missing", {}), ("null", {"code": None}), ("5 digits", {"code": "12345"}),
                        ("letters", {"code": "abcdef"}), ("int", {"code": 123456}), ("wrong", {"code": "000000" if code != "000000" else "111111"})]:
        r.req("validate-email " + label, su, "POST", A + "/auth/validate-email", json=body)
    r.req("validate-email no body", su, "POST", A + "/auth/validate-email")
    r.req("validate-email anon", anon, "POST", A + "/auth/validate-email", json={"code": code})
    r.req("validate-email ok", su, "POST", A + "/auth/validate-email", json={"code": code})
    r.req("validate-email again", su, "POST", A + "/auth/validate-email", json={"code": code})
    r.req("validate-code after verified", su, "POST", A + "/auth/validate-code")

    # ---- sign-in ----
    si = A + "/auth/sign-in"
    for label, kw in [
        ("empty body", {}),
        ("json {}", {"json": {}}),
        ("unknown email", {"json": {"email": "nobody@example.com", "password": "password1"}}),
        ("bad email", {"json": {"email": "bad", "password": "password1"}}),
        ("short password", {"json": {"email": su_email, "password": "a"}}),
        ("wrong password", {"json": {"email": su_email, "password": "wrongpass1"}}),
        ("upper email", {"json": {"email": su_email.upper(), "password": "password1"}}),
    ]:
        r.req("sign-in " + label, session(), "POST", si, **kw)
    r.req("sign-in ok", session(), "POST", si, json={"email": su_email, "password": "password1"})
    r.req("status anon", anon, "GET", si)
    r.req("status junk cookie", session(), "GET", si, cookies={"access_token": "abc"})
    r.req("status junk both", session(), "GET", si, cookies={"access_token": "abc", "refresh_token": "def"})
    rt = su.cookies.get("refresh_token")
    r.req("status refresh only", session(), "GET", si, cookies={"refresh_token": rt})
    r.req("status junk access + valid refresh", session(), "GET", si, cookies={"access_token": "abc", "refresh_token": rt})
    r.req("refresh anon", anon, "POST", A + "/auth/refresh")
    r.req("refresh junk", session(), "POST", A + "/auth/refresh", cookies={"refresh_token": "abc"})
    tmp = sign_in(su_email, "password1")
    r.req("refresh ok", tmp, "POST", A + "/auth/refresh")
    r.req("sign-out anon", anon, "DELETE", si)
    r.req("sign-out junk", session(), "DELETE", si, cookies={"refresh_token": "abc"})
    r.req("sign-out ok", tmp, "DELETE", si)
    r.req("refresh after sign-out", session(), "POST", A + "/auth/refresh", cookies={"refresh_token": tmp.cookies.get("refresh_token") or ""})

    # lock: a separate account, 5 failures
    lk_email = uniq("lock") + "@example.com"
    session().post(r.base + up, json={"email": lk_email, "password": "password1"})
    for i in range(6):
        r.req(f"lock fail {i + 1}", session(), "POST", si, json={"email": lk_email, "password": "wrongpass1"})
    r.req("lock right password", session(), "POST", si, json={"email": lk_email, "password": "password1"})

    # ---- sign-in-from-token ----
    sft = A + "/auth/sign-in-from-token"
    r.req("sft no usecase", su, "GET", sft)
    r.req("sft anon", anon, "GET", sft, params={"usecase": "authentication"})
    r.req("sft authentication", su, "GET", sft, params={"usecase": "authentication"})
    r.req("sft other app", su, "GET", sft, params={"usecase": "app1"})

    # ---- profile (/api/users POST, PATCH) ----
    us = A + "/users"
    for label, body in [
        ("missing all", {}),
        ("empty strings", {"employee_num": "", "last_name": "", "first_name": ""}),
        ("long", {"employee_num": "1" * 12, "last_name": "a" * 51, "first_name": "b" * 51}),
        ("phs 3", {"employee_num": "100", "last_name": "山田", "first_name": "太郎", "phs_number": "123"}),
        ("int employee_num", {"employee_num": 100, "last_name": "山田", "first_name": "太郎"}),
    ]:
        r.req("register profile " + label, su, "POST", us, json=body)
    r.req("register profile anon", anon, "POST", us, json={"employee_num": "100", "last_name": "山田", "first_name": "太郎"})
    emp = str(70000000000 + counter["n"])
    r.req("register profile ok", su, "POST", us, json={"employee_num": emp, "last_name": "山田", "first_name": "太郎", "phs_number": "1234"})
    r.req("register profile twice", su, "POST", us, json={"employee_num": emp, "last_name": "山田", "first_name": "太郎"})
    r.req("status after profile", su, "GET", si)
    r.req("update profile ok", su, "PATCH", us, json={"employee_num": emp, "last_name": "佐藤", "first_name": "花子"})
    r.req("update profile invalid", su, "PATCH", us, json={"employee_num": "", "last_name": "", "first_name": ""})
    r.req("update profile anon", anon, "PATCH", us, json={"employee_num": emp, "last_name": "a", "first_name": "b"})
    nop = session()
    nop_email = uniq("np") + "@example.com"
    nop.post(r.base + up, json={"email": nop_email, "password": "password1"})
    r.req("update profile without profile", nop, "PATCH", us, json={"employee_num": "99", "last_name": "a", "first_name": "b"})
    r.req("register duplicate employee_num", nop, "POST", us, json={"employee_num": emp, "last_name": "a", "first_name": "b"})

    # ---- admin creates users ----
    au = A + "/auth/users"
    for label, body in [
        ("empty", {}),
        ("bad email", {"email": "bad", "employee_num": "1", "last_name": "a", "first_name": "b"}),
        ("bad email + bad names", {"email": "bad", "employee_num": "", "last_name": "", "first_name": ""}),
        ("missing names", {"email": uniq("au") + "@example.com"}),
        ("dup email", {"email": su_email, "employee_num": "555", "last_name": "a", "first_name": "b"}),
        ("dup employee_num", {"email": uniq("au") + "@example.com", "employee_num": emp, "last_name": "a", "first_name": "b"}),
        ("long employee_num", {"email": uniq("au") + "@example.com", "employee_num": "1" * 12, "last_name": "a", "first_name": "b"}),
        ("phs 5", {"email": uniq("au") + "@example.com", "employee_num": "556", "last_name": "a", "first_name": "b", "phs_number": "12345"}),
    ]:
        r.req("create user " + label, admin, "POST", au, json=body)
    r.req("create user no body", admin, "POST", au)
    r.req("create user non-admin", su, "POST", au, json={"email": uniq("au") + "@example.com", "employee_num": "557", "last_name": "a", "first_name": "b"})
    r.req("create user anon", anon, "POST", au, json={"email": uniq("au") + "@example.com", "employee_num": "558", "last_name": "a", "first_name": "b"})
    u1_email = uniq("u") + "@example.com"
    r.req("create user ok", admin, "POST", au, json={"email": u1_email, "employee_num": str(80000000000 + counter["n"]), "last_name": "鈴木", "first_name": "一郎", "phs_number": None})
    new_mail = mb.wait_for(u1_email, "ユーザー作成のお知らせ")
    u1_code = new_mail.link_code()

    # ---- validate-code (link) & reset-password ----
    vc = A + "/auth/validate-code"
    r.req("link code missing", session(), "GET", vc)
    r.req("link code junk", session(), "GET", vc, params={"code": "x" * 64})
    r.req("link code empty", session(), "GET", vc, params={"code": ""})
    rp = A + "/auth/reset-password"
    r.req("reset-password no cookie", session(), "POST", rp, json={"password": "password1"})
    r.req("reset-password junk cookie", session(), "POST", rp, json={"password": "password1"}, cookies={"reset_token": "abc"})
    lk = session()
    r.req("link code ok", lk, "GET", vc, params={"code": u1_code})
    r.req("reset-password short", lk, "POST", rp, json={"password": "a"})
    r.req("reset-password missing", lk, "POST", rp, json={})
    r.req("reset-password ok", lk, "POST", rp, json={"password": "password2"})
    r.req("reset-password reuse", lk, "POST", rp, json={"password": "password3"})
    r.req("link code reuse", session(), "GET", vc, params={"code": u1_code})
    u1 = sign_in(u1_email, "password2")
    rs = A + "/auth/reset-password-send-url"
    r.req("send reset missing", session(), "POST", rs, json={})
    r.req("send reset bad email", session(), "POST", rs, json={"email": "bad"})
    r.req("send reset unknown", session(), "POST", rs, json={"email": "nobody@example.com"})
    r.req("send reset ok", session(), "POST", rs, json={"email": u1_email})

    # ---- change password ----
    pw = A + "/auth/password"
    for label, body in [("empty", {}), ("wrong current", {"password": "wrongpass1", "new_password": "password9"}),
                        ("short new", {"password": "password2", "new_password": "a"}),
                        ("same", {"password": "password2", "new_password": "password2"}),
                        ("null new", {"password": "password2", "new_password": None})]:
        r.req("change password " + label, u1, "PATCH", pw, json=body)
    r.req("change password no body", u1, "PATCH", pw)
    r.req("change password anon", anon, "PATCH", pw, json={"password": "password2", "new_password": "password9"})
    r.req("change password ok", u1, "PATCH", pw, json={"password": "password2", "new_password": "password9"})
    u1 = sign_in(u1_email, "password9")
    u1_id = u1.get(r.base + si).json()["id"]
    su_id = su.get(r.base + si).json()["id"]

    # ---- users read ----
    r.req("users list anon", anon, "GET", us)
    r.req("users list ids", anon, "GET", us, params={"user_id": [1, u1_id]})
    r.req("users list bad id", anon, "GET", us, params={"user_id": "abc"})
    r.req("users list only_before_assign", anon, "GET", us, params={"only_before_assign": "true"})
    r.req("users list only_before_assign bad", anon, "GET", us, params={"only_before_assign": "maybe"})
    r.req("users list email", anon, "GET", us, params={"email": u1_email})
    r.req("users list email partial", anon, "GET", us, params={"email": u1_email[:5]})
    r.req("user detail", anon, "GET", f"{us}/{u1_id}")
    r.req("user detail admin", anon, "GET", f"{us}/1")
    r.req("user detail no profile", anon, "GET", f"{us}/{nop.get(r.base + si).json()['id']}")
    r.req("user detail unknown", anon, "GET", f"{us}/999999")
    r.req("user detail bad", anon, "GET", f"{us}/abc")
    r.req("user detail zero", anon, "GET", f"{us}/0")

    # ---- admin flag ----
    for label, sess, path in [
        ("anon", anon, f"{us}/{u1_id}/admin/1"),
        ("non-admin", su, f"{us}/{u1_id}/admin/1"),
        ("bad flag", admin, f"{us}/{u1_id}/admin/abc"),
        ("flag 2", admin, f"{us}/{u1_id}/admin/2"),
        ("unknown user", admin, f"{us}/999999/admin/1"),
        ("bad user", admin, f"{us}/abc/admin/1"),
        ("grant", admin, f"{us}/{u1_id}/admin/1"),
        ("grant again", admin, f"{us}/{u1_id}/admin/1"),
        ("revoke", admin, f"{us}/{u1_id}/admin/0"),
        ("self revoke", admin, f"{us}/1/admin/0"),
    ]:
        r.req("admin flag " + label, sess, "PATCH", path)

    # ---- organizations ----
    og = A + "/organizations"
    r.req("orgs list empty", anon, "GET", og)
    for label, sess, body in [
        ("anon", anon, {"name": "x"}),
        ("non-admin", su, {"name": "x"}),
        ("empty", admin, {}),
        ("blank", admin, {"name": ""}),
        ("long", admin, {"name": "a" * 51}),
        ("int name", admin, {"name": 1}),
        ("unknown parent", admin, {"name": "x", "parent": 9999}),
        ("bad parent", admin, {"name": "x", "parent": "abc"}),
    ]:
        r.req("org create " + label, sess, "POST", og, json=body)
    top = r.req("org create top", admin, "POST", og, json={"name": "本社"}).json()
    r.req("org create top dup", admin, "POST", og, json={"name": "本社"})
    child = r.req("org create child", admin, "POST", og, json={"name": "営業部", "parent": top["id"]}).json()
    r.req("org create child dup", admin, "POST", og, json={"name": "営業部", "parent": top["id"]})
    r.req("org create child same name as top", admin, "POST", og, json={"name": "本社", "parent": top["id"]})
    gc = r.req("org create grandchild", admin, "POST", og, json={"name": "一課", "parent": child["id"]}).json()
    r.req("org create parent null", admin, "POST", og, json={"name": "支社", "parent": None})
    r.req("orgs list", anon, "GET", og)
    for name, oid in [("top", top["id"]), ("child", child["id"]), ("grandchild", gc["id"]), ("unknown", 9999), ("bad", "abc")]:
        r.req(f"org detail {name}", anon, "GET", f"{og}/{oid}")
        r.req(f"org parents {name}", anon, "GET", f"{og}/{oid}/parents")
        r.req(f"org children {name}", anon, "GET", f"{og}/{oid}/children")
        r.req(f"org members {name}", anon, "GET", f"{og}/{oid}/members")
    mem = f"{og}/{child['id']}/members"
    for label, sess, body in [("anon", anon, {"user_id": u1_id}), ("non-admin", su, {"user_id": u1_id}),
                              ("empty", admin, {}), ("bad", admin, {"user_id": "abc"}),
                              ("unknown user", admin, {"user_id": 999999}), ("no profile", admin, {"user_id": nop.get(r.base + si).json()["id"]})]:
        r.req("assign " + label, sess, "POST", mem, json=body)
    r.req("assign unknown org", admin, "POST", f"{og}/9999/members", json={"user_id": u1_id})
    r.req("assign ok", admin, "POST", mem, json={"user_id": u1_id})
    r.req("assign again", admin, "POST", mem, json={"user_id": u1_id})
    r.req("assign to other org", admin, "POST", f"{og}/{gc['id']}/members", json={"user_id": u1_id})
    r.req("assign su", admin, "POST", mem, json={"user_id": su_id})
    r.req("members after assign", anon, "GET", mem)
    r.req("org detail after assign", anon, "GET", f"{og}/{child['id']}")
    r.req("user detail with org", anon, "GET", f"{us}/{u1_id}")
    r.req("users only_before_assign after", anon, "GET", us, params={"only_before_assign": "true"})
    u1.post(r.base + A + "/auth/refresh")
    r.req("status with org", u1, "GET", si)
    r.req("unassign anon", anon, "DELETE", f"{mem}/{u1_id}")
    r.req("unassign non-admin", su, "DELETE", f"{mem}/{u1_id}")
    r.req("unassign not member", admin, "DELETE", f"{og}/{top['id']}/members/{u1_id}")
    r.req("unassign unknown user", admin, "DELETE", f"{mem}/999999")
    r.req("unassign ok", admin, "DELETE", f"{mem}/{u1_id}")
    r.req("unassign again", admin, "DELETE", f"{mem}/{u1_id}")
    r.req("org delete anon", anon, "DELETE", f"{og}/{gc['id']}")
    r.req("org delete non-admin", su, "DELETE", f"{og}/{gc['id']}")
    r.req("org delete with children", admin, "DELETE", f"{og}/{top['id']}")
    r.req("org delete unknown", admin, "DELETE", f"{og}/9999")
    r.req("org delete grandchild", admin, "DELETE", f"{og}/{gc['id']}")
    r.req("org delete grandchild again", admin, "DELETE", f"{og}/{gc['id']}")
    r.req("org detail deleted", anon, "GET", f"{og}/{gc['id']}")
    r.req("org parents deleted", anon, "GET", f"{og}/{gc['id']}/parents")
    r.req("org create under deleted", admin, "POST", og, json={"name": "二課", "parent": gc["id"]})
    r.req("org create same name as deleted", admin, "POST", og, json={"name": "一課", "parent": child["id"]})
    r.req("org delete with member", admin, "DELETE", f"{og}/{child['id']}")
    r.req("orgs list end", anon, "GET", og)

    # ---- sites / ogp ----
    st = A + "/sites"
    r.req("sites anon", anon, "GET", st)
    r.req("sites user", su, "GET", st)
    for label, sess, body in [("non-admin", su, {"url": "https://a.example.com"}), ("empty", admin, {}),
                              ("null", admin, {"url": None}), ("blank", admin, {"url": ""}),
                              ("no scheme", admin, {"url": "example.com"}), ("ftp", admin, {"url": "ftp://example.com"}),
                              ("int", admin, {"url": 1})]:
        r.req("site add " + label, sess, "POST", st, json=body)
    site = r.req("site add ok", admin, "POST", st, json={"url": "https://Site.Example.COM"}).json()
    r.req("site add path", admin, "POST", st, json={"url": "https://site.example.com/a/b?x=1#f"})
    r.req("site add dup", admin, "POST", st, json={"url": "https://site.example.com/"})
    r.req("sites list", su, "GET", st)
    r.req("ogp anon", anon, "GET", A + "/ogp", params={"url": "https://site.example.com"})
    r.req("ogp missing", su, "GET", A + "/ogp")
    r.req("ogp unregistered", su, "GET", A + "/ogp", params={"url": "https://other.example.com"})
    r.req("ogp bad url", su, "GET", A + "/ogp", params={"url": "abc"})
    r.req("ogp unreachable", su, "GET", A + "/ogp", params={"url": "https://site.example.com"})
    r.req("site delete non-admin", su, "DELETE", f"{st}/{site['id']}")
    r.req("site delete unknown", admin, "DELETE", f"{st}/9999")
    r.req("site delete bad", admin, "DELETE", f"{st}/abc")
    r.req("site delete ok", admin, "DELETE", f"{st}/{site['id']}")
    r.req("site delete again", admin, "DELETE", f"{st}/{site['id']}")

    # ---- tokens for other applications ----
    tk = A + "/tokens"
    r.req("jwks", anon, "GET", tk + "/jwks")
    for label, sess, body in [("anon", anon, {"usecase": "app1"}), ("missing", u1, {}), ("authentication", u1, {"usecase": "authentication"}),
                              ("empty", u1, {"usecase": ""}), ("int", u1, {"usecase": 1}), ("no profile", nop, {"usecase": "app1"})]:
        r.req("app token " + label, sess, "POST", tk, json=body)
    t = r.req("app token ok", u1, "POST", tk, json={"usecase": "app1"}).json()
    rf = tk + "/refresh"
    r.req("app refresh no bearer", anon, "POST", rf, json={"usecase": "app1"})
    r.req("app refresh basic", anon, "POST", rf, json={"usecase": "app1"}, headers={"Authorization": "Basic abc"})
    r.req("app refresh junk", anon, "POST", rf, json={"usecase": "app1"}, headers={"Authorization": "Bearer abc"})
    r.req("app refresh other usecase", anon, "POST", rf, json={"usecase": "app2"}, headers={"Authorization": "Bearer " + t["refresh_token"]})
    r.req("app refresh missing usecase", anon, "POST", rf, json={}, headers={"Authorization": "Bearer " + t["refresh_token"]})
    r.req("app refresh ok", anon, "POST", rf, json={"usecase": "app1"}, headers={"Authorization": "Bearer " + t["refresh_token"]})
    r.req("app refresh with own refresh token", anon, "POST", rf, json={"usecase": "authentication"},
          headers={"Authorization": "Bearer " + u1.cookies.get("refresh_token")})
    r.req("my sessions anon", anon, "GET", tk + "/my")
    my = r.req("my sessions", u1, "GET", tk + "/my").json()
    r.req("all sessions non-admin", u1, "GET", tk)
    r.req("all sessions admin", admin, "GET", tk)
    key = my[0]["key"] if my else "x"
    r.req("remove session other user", su, "DELETE", f"{tk}/my/key/{key}")
    r.req("remove session unknown", u1, "DELETE", f"{tk}/my/key/unknown")
    r.req("remove session ok", u1, "DELETE", f"{tk}/my/key/{key}")
    r.req("my sessions after remove", u1, "GET", tk + "/my")


    # ---- request format probes ----
    r.req("patch invalid json", su, "PATCH", us, data="abc", headers={"Content-Type": "application/json"})
    r.req("patch truncated json", su, "PATCH", us, data='{"employee_num": ', headers={"Content-Type": "application/json"})
    r.req("post invalid json", session(), "POST", si, data="{bad", headers={"Content-Type": "application/json"})
    r.req("post json no content-type", session(), "POST", si, data=json.dumps({"email": su_email, "password": "password1"}))
    r.req("post json text/plain", session(), "POST", si, data=json.dumps({"email": su_email, "password": "password1"}), headers={"Content-Type": "text/plain"})
    r.req("post json null", session(), "POST", si, data="null", headers={"Content-Type": "application/json"})
    r.req("post json string", session(), "POST", si, json="abc")
    r.req("post json number", session(), "POST", si, json=1)
    r.req("patch no body", su, "PATCH", us)
    r.req("patch json null", su, "PATCH", us, data="null", headers={"Content-Type": "application/json"})
    r.req("post form", session(), "POST", si, data={"email": su_email, "password": "password1"})
    for label, p_ in [("1.0", "1.0"), ("+1", "+1"), ("space", "%201"), ("huge", "99999999999999999999"), ("negative", "-1"), ("hex", "0x1"), ("underscore", "9_999")]:
        r.req("user detail " + label, anon, "GET", f"{us}/{p_}")
    r.req("org detail huge", anon, "GET", f"{og}/99999999999999999999")
    r.req("users list csv", anon, "GET", us, params={"user_id": "1,2"})
    r.req("users list empty id", anon, "GET", us, params={"user_id": ""})
    r.req("users list bool variants", anon, "GET", us, params={"only_before_assign": "yes"})
    r.req("users list bool 1", anon, "GET", us, params={"only_before_assign": "1"})
    r.req("assign float id", admin, "POST", f"{og}/{top['id']}/members", json={"user_id": float(u1_id)})
    r.req("assign float frac", admin, "POST", f"{og}/{top['id']}/members", json={"user_id": 1.5})
    r.req("assign bool", admin, "POST", f"{og}/{top['id']}/members", json={"user_id": True})
    r.req("assign string num", admin, "POST", f"{og}/{top['id']}/members", json={"user_id": str(u1_id)})
    r.req("unassign after probes", admin, "DELETE", f"{og}/{top['id']}/members/{u1_id}")
    r.req("org create emoji 50", admin, "POST", og, json={"name": "😀" * 50})
    r.req("org create emoji 51", admin, "POST", og, json={"name": "😀" * 51})
    r.req("org create parent float", admin, "POST", og, json={"name": "f", "parent": float(top["id"])})
    r.req("org create parent string", admin, "POST", og, json={"name": "g", "parent": str(top["id"])})
    acc = u1.cookies.get("access_token")
    r.req("sft bearer authentication", anon, "GET", sft, params={"usecase": "authentication"}, headers={"Authorization": "Bearer " + acc})
    r.req("sft bearer other", anon, "GET", sft, params={"usecase": "app1"}, headers={"Authorization": "Bearer " + acc})
    r.req("sft basic", anon, "GET", sft, params={"usecase": "authentication"}, headers={"Authorization": "Basic " + acc})
    r.req("sft bearer only", anon, "GET", sft, params={"usecase": "authentication"}, headers={"Authorization": "Bearer"})
    r.req("sft bearer lower", anon, "GET", sft, params={"usecase": "authentication"}, headers={"Authorization": "bearer " + acc})
    r.req("sft bearer junk", anon, "GET", sft, params={"usecase": "authentication"}, headers={"Authorization": "Bearer abc"})
    r.req("app refresh bearer only", anon, "POST", rf, json={"usecase": "app1"}, headers={"Authorization": "Bearer"})
    r.req("app refresh bearer lower", anon, "POST", rf, json={"usecase": "app1"}, headers={"Authorization": "bearer abc"})
    r.req("app refresh no body", anon, "POST", rf, headers={"Authorization": "Bearer abc"})

    # 0.0.12 and older have no system users
    if SYSTEM_USERS:
        # ---- system users ----
        v2 = A + "/v2"
        sy = v2 + "/system-users"
        r.req("sysusers anon", anon, "GET", sy)
        for label, body in [("empty", {}), ("blank", {"username": ""}), ("long", {"username": "a" * 65}),
                            ("null name", {"username": None}), ("int name", {"username": 1}),
                            ("urls not list", {"username": uniq("sy"), "application_urls": "x"}),
                            ("urls ints", {"username": uniq("sy"), "application_urls": [1]}),
                            ("ids not list", {"username": uniq("sy"), "application_ids": "x"})]:
            r.req("sysuser create " + label, u1, "POST", sy, json=body)
        name = uniq("sy")
        sx = r.req("sysuser create ok", u1, "POST", sy, json={"username": name, "application_ids": ["a"], "application_urls": ["https://a", "https://b"]}).json()
        r.req("sysuser create dup", u1, "POST", sy, json={"username": name})
        sx2 = r.req("sysuser create second", su, "POST", sy, json={"username": uniq("sy")}).json()
        sid = sx["id"]
        for label, params in [("default", {}), ("owner", {"owner_id": u1_id}), ("owner bad", {"owner_id": "abc"}),
                              ("active all", {"is_active": "all"}), ("active bad", {"is_active": "1"}),
                              ("deleted true", {"is_deleted": "true"}), ("owner 0", {"owner_id": 0})]:
            res = r.req("sysuser list " + label, admin, "GET", sy, params=params)
        r.req("sysuser detail", su, "GET", f"{sy}/{sid}")
        r.req("sysuser detail unknown", su, "GET", f"{sy}/sysuser-xxxx")
        r.req("sysuser detail weird id", su, "GET", f"{sy}/abc")
        r.req("sysuser rename other", su, "PATCH", f"{sy}/{sid}", json={"username": "x"})
        r.req("sysuser rename empty body", u1, "PATCH", f"{sy}/{sid}", json={})
        r.req("sysuser rename to dup", u1, "PATCH", f"{sy}/{sid}", json={"username": sx2["username"]})
        r.req("sysuser rename ok", u1, "PATCH", f"{sy}/{sid}", json={"username": uniq("sy")})
        au_ = f"{sy}/{sid}/application-urls"
        r.req("urls add", u1, "POST", au_, json={"application_urls": ["https://c", "https://a"]})
        r.req("urls add empty body", u1, "POST", au_, json={})
        r.req("urls add not list", u1, "POST", au_, json={"application_urls": "x"})
        r.req("urls remove", u1, "DELETE", au_, json={"application_urls": ["https://a"]})
        r.req("urls remove no body", u1, "DELETE", au_)
        r.req("urls add no body", u1, "POST", au_)
        r.req("sysuser create no body", u1, "POST", sy)
        r.req("sysuser rename no body", u1, "PATCH", f"{sy}/{sid}")
        r.req("urls add other", su, "POST", au_, json={"application_urls": ["https://z"]})
        ak = f"{sy}/{sid}/access-keys"
        for label, body in [("empty", {}), ("name null", {"name": None}), ("long name", {"name": "a" * 65}),
                            ("amount no unit", {"name": "k", "expires_in": 1}), ("unit only", {"name": "k", "expires_in_unit": "day"}),
                            ("bad unit", {"name": "k", "expires_in": 1, "expires_in_unit": "week"}),
                            ("negative", {"name": "k", "expires_in": -1, "expires_in_unit": "day"}),
                            ("amount string", {"name": "k", "expires_in": "1", "expires_in_unit": "day"}),
                            ("amount float", {"name": "k", "expires_in": 1.5, "expires_in_unit": "day"}),
                            ("zero", {"name": "k0", "expires_in": 0, "expires_in_unit": "day"}),
                            ("empty name", {"name": ""})]:
            r.req("key issue " + label, u1, "POST", ak, json=body)
        r.req("key issue other", su, "POST", ak, json={"name": "k"})
        k1 = r.req("key issue ok", u1, "POST", ak, json={"name": "k1", "description": "d", "expires_in": 1, "expires_in_unit": "year"}).json()
        r.req("keys list", su, "GET", ak)
        r.req("keys list unknown user", su, "GET", f"{sy}/sysuser-xxxx/access-keys")
        r.req("key detail", su, "GET", f"{ak}/{k1['id']}")
        r.req("key detail unknown", su, "GET", f"{ak}/00000000-0000-4000-8000-000000000000")
        r.req("key detail bad", su, "GET", f"{ak}/abc")
        for label, body in [("empty", {}), ("null", {"is_active": None}), ("string yes", {"is_active": "yes"}),
                            ("string bad", {"is_active": "maybe"}), ("int 0", {"is_active": 0}), ("int 2", {"is_active": 2})]:
            r.req("key patch " + label, u1, "PATCH", f"{ak}/{k1['id']}", json=body)
        r.req("key patch true", u1, "PATCH", f"{ak}/{k1['id']}", json={"is_active": True})
        r.req("key patch no body", u1, "PATCH", f"{ak}/{k1['id']}")
        r.req("key issue no body", u1, "POST", ak)

        # tokens for system users
        tok = v2 + "/tokens"
        secret = k1["access_key"]
        for label, kw in [
            ("no header", {"json": {"grant_type": "access_key"}}),
            ("no body", {"headers": {"Authorization": "Basic " + secret}}),
            ("bad grant", {"json": {"grant_type": "password"}, "headers": {"Authorization": "Basic " + secret}}),
            ("bearer for key", {"json": {"grant_type": "access_key"}, "headers": {"Authorization": "Bearer " + secret}}),
            ("basic lower", {"json": {"grant_type": "access_key"}, "headers": {"Authorization": "basic " + secret}}),
            ("unknown key", {"json": {"grant_type": "access_key"}, "headers": {"Authorization": "Basic nope"}}),
            ("basic empty", {"json": {"grant_type": "access_key"}, "headers": {"Authorization": "Basic "}}),
            ("only scheme", {"json": {"grant_type": "access_key"}, "headers": {"Authorization": "Basic"}}),
            ("grant int", {"json": {"grant_type": 1}, "headers": {"Authorization": "Basic " + secret}}),
            ("no body no header", {}),
            ("no body with header", {"headers": {"Authorization": "Basic " + secret}}),
        ]:
            r.req("v2 token " + label, anon, "POST", tok, **kw)
        t2 = r.req("v2 token ok", anon, "POST", tok, json={"grant_type": "access_key"}, headers={"Authorization": "Basic " + secret}).json()
        r.req("v2 refresh basic", anon, "POST", tok, json={"grant_type": "refresh_token"}, headers={"Authorization": "Basic " + t2["refresh_token"]})
        r.req("v2 refresh junk", anon, "POST", tok, json={"grant_type": "refresh_token"}, headers={"Authorization": "Bearer abc"})
        r.req("v2 refresh with access token", anon, "POST", tok, json={"grant_type": "refresh_token"}, headers={"Authorization": "Bearer " + t2["access_token"]})
        r.req("v2 refresh ok", anon, "POST", tok, json={"grant_type": "refresh_token"}, headers={"Authorization": "Bearer " + t2["refresh_token"]})
        r.req("v2 token for user status", anon, "GET", si, cookies={"access_token": t2["access_token"]})
        tt = v2 + "/temporary-tokens"
        r.req("temp none", anon, "POST", tt)
        r.req("temp bearer", anon, "POST", tt, headers={"Authorization": "Bearer " + secret})
        r.req("temp unknown", anon, "POST", tt, headers={"Authorization": "Basic nope"})
        r.req("temp ok", anon, "POST", tt, headers={"Authorization": "Basic " + secret})
        r.req("temp ok with body", anon, "POST", tt, headers={"Authorization": "Basic " + secret}, json={"x": 1})
        # inactive key
        r.req("key patch false", u1, "PATCH", f"{ak}/{k1['id']}", json={"is_active": False})
        r.req("v2 token inactive key", anon, "POST", tok, json={"grant_type": "access_key"}, headers={"Authorization": "Basic " + secret})
        r.req("v2 refresh after key off", anon, "POST", tok, json={"grant_type": "refresh_token"}, headers={"Authorization": "Bearer " + t2["refresh_token"]})
        # no urls
        nourl = r.req("sysuser create no urls", u1, "POST", sy, json={"username": uniq("sy")}).json()
        k3 = r.req("key issue for no urls", u1, "POST", f"{sy}/{nourl['id']}/access-keys", json={"name": "k"}).json()
        r.req("v2 token no urls", anon, "POST", tok, json={"grant_type": "access_key"}, headers={"Authorization": "Basic " + k3["access_key"]})
        # delete
        r.req("sysuser delete with keys", u1, "DELETE", f"{sy}/{sid}")
        r.req("key delete other", su, "DELETE", f"{ak}/{k1['id']}")
        r.req("key delete unknown", u1, "DELETE", f"{ak}/00000000-0000-4000-8000-000000000000")
        r.req("key delete ok", u1, "DELETE", f"{ak}/{k1['id']}")
        r.req("key delete again", u1, "DELETE", f"{ak}/{k1['id']}")
        r.req("sysuser delete other", su, "DELETE", f"{sy}/{sid}")
        r.req("sysuser delete ok", u1, "DELETE", f"{sy}/{sid}")
        r.req("sysuser delete again", u1, "DELETE", f"{sy}/{sid}")
        r.req("sysuser detail deleted", u1, "GET", f"{sy}/{sid}")
        r.req("sysuser rename deleted", u1, "PATCH", f"{sy}/{sid}", json={"username": uniq("sy")})
        r.req("key issue deleted", u1, "POST", ak, json={"name": "k"})
        r.req("keys list deleted", u1, "GET", ak)
        r.req("sysuser list deleted", admin, "GET", sy, params={"is_deleted": "true", "is_active": "all"})
        r.req("v2 refresh deleted", anon, "POST", tok, json={"grant_type": "refresh_token"}, headers={"Authorization": "Bearer " + t2["refresh_token"]})
        r.req("sysuser create name of deleted", u1, "POST", sy, json={"username": sx["username"]})

    # ---- sign out & cookies ----
    r.req("sign-out u1", u1, "DELETE", si)
    r.req("status after sign-out", u1, "GET", si)

    # ---- mails ----
    time.sleep(2)
    mails = []
    for addr in [su_email, u1_email, lk_email, nop_email]:
        for m in mb.messages_to(addr):
            body = re.sub(r"[A-Za-z0-9]{20,}", "<code>", m.text)
            body = re.sub(r"\b\d{6}\b", "<6digits>", body)
            mails.append({"to": addr, "subject": m.subject, "body": body})
    r.records.append({"label": "mails", "mails": mails})

    # Last: the Python version creates another account here, which would renumber every later user.
    r.req("sign-up duplicate other case", session(), "POST", up, json={"email": su_email.upper(), "password": "password1"})


def cors_scenario(r, stack):
    anon = requests.Session()
    for origin in ["https://app1.example.com", "https://app1.example.com/", "https://evil.example.com", "null", ""]:
        r.req(f"cors get {origin!r}", anon, "GET", "/api/health-check", headers={"Origin": origin})
        r.req(f"cors get cookie {origin!r}", anon, "GET", "/api/health-check", headers={"Origin": origin, "Cookie": "a=b"})
        r.req(f"cors 404 {origin!r}", anon, "GET", "/api/nope", headers={"Origin": origin})
        for m in ["POST", "TRACE", "post"]:
            r.req(f"cors preflight {m} {origin!r}", anon, "OPTIONS", "/api/auth/sign-in",
                  headers={"Origin": origin, "Access-Control-Request-Method": m, "Access-Control-Request-Headers": "X-Custom, Content-Type"})
    r.req("cors preflight no acrm", anon, "OPTIONS", "/api/auth/sign-in", headers={"Origin": "https://app1.example.com"})
    r.req("cors preflight empty acrm", anon, "OPTIONS", "/api/auth/sign-in", headers={"Origin": "https://app1.example.com", "Access-Control-Request-Method": ""})



def run(image, results, key):
    stack_mod.TARGET_IMAGE = image
    st = AuthStack()
    if MODE == "cors":
        st._api.with_env("CORS_ALLOWED_ORIGINS", "https://app1.example.com/, https://app2.example.com")
    st.start()
    try:
        counter["n"] = 0
        rec = Recorder(st.api_url)
        (cors_scenario if MODE == "cors" else scenario)(rec, st)
        results[key] = rec.records
    except Exception:
        print(st.api_logs()[-5000:])
        raise
    finally:
        st.stop()


# ---- comparing ----

USER_KEYS = {"user_id", "owner_id", "created_by"}
ORG_KEYS = {"organization_id", "parent"}
# Lists whose order is not part of the contract: sets in the Python version, or sorted by random IDs.
UNORDERED_KEYS = {"application_urls", "aud", "access_keys", "system_users"}
UNORDERED_LABELS = ("sysuser list", "keys list", "my sessions", "all sessions")


class IdMap:
    """Numbers IDs in order of appearance: the Python version also uses up IDs on failed inserts."""

    def __init__(self):
        self.m = {}

    def get(self, v):
        if v not in self.m:
            self.m[v] = f"<{len(self.m) + 1}>"
        return self.m[v]


def namespace(label, key, parent):
    if key in USER_KEYS or (key == "id" and parent == "users"):
        return "user"
    if key in ORG_KEYS:
        return "org"
    if key == "id":
        if label.startswith(("org", "orgs")):
            return "org"
        if label.startswith(("site", "sites")):
            return "site"
        return "user"
    return None


def canonical(v, maps, label, key=None, parent=None):
    if isinstance(v, dict):
        return {k: canonical(x, maps, label, k, key) for k, x in v.items()}
    if isinstance(v, list):
        items = [canonical(x, maps, label, key, parent) for x in v]
        if key in UNORDERED_KEYS or label.startswith(UNORDERED_LABELS):
            items.sort(key=lambda x: json.dumps(x, sort_keys=True, ensure_ascii=False))
        return items
    if isinstance(v, str):
        v = re.sub(r"<uuid\d+>", "<uuid>", v)
        v = re.sub(r"<s(\d)_\d+>", r"<secret\1>", v)
        # Redirects carry the port of each server.
        return re.sub(r"^http://127\.0\.0\.1:\d+", "http://<server>", v)
    if key in ("iat", "exp", "token_exp") and isinstance(v, (int, float)):
        return "<time>"
    if isinstance(v, int) and not isinstance(v, bool):
        ns = namespace(label, key, parent)
        if ns and (v > 1 or ns != "user"):  # user 1 is the startup admin in both
            return ns + maps[ns].get(v)
    return v


def without_added(v, added):
    """Drops the added fields from users (objects with an employee number) at any depth."""
    if isinstance(v, dict):
        return {k: without_added(x, added) for k, x in v.items() if not ("employee_num" in v and k in added)}
    if isinstance(v, list):
        return [without_added(x, added) for x in v]
    return v


def compare(py, go, added_user_fields=()):
    maps_py = {k: IdMap() for k in ("user", "org", "site")}
    maps_go = {k: IdMap() for k in ("user", "org", "site")}
    diffs = {}
    for a, b in zip(py, go):
        a2 = canonical(a, maps_py, a["label"])
        b2 = canonical(without_added(b, set(added_user_fields)), maps_go, b["label"])
        if a2 != b2:
            diffs[a["label"]] = {k: {"python": a2.get(k), "go": b2.get(k)}
                                 for k in sorted(set(a2) | set(b2)) if a2.get(k) != b2.get(k)}
    return diffs


def main():
    results = {}
    run(PYTHON_IMAGE, results, "python")
    run(TARGET_IMAGE, results, "go")
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    (OUT_DIR / "compat-diff.json").write_text(json.dumps(results, ensure_ascii=False, indent=1))
    if len(results["python"]) != len(results["go"]):
        print(f"NG: the runs differ in length ({len(results['python'])} / {len(results['go'])})")
        return 1

    known_all = json.loads(KNOWN.read_text())
    diffs = compare(results["python"], results["go"], known_all.get("added_user_fields", {}))
    known = known_all[MODE]
    unexpected = [label for label in diffs if label not in known]
    gone = [label for label in known if label not in diffs]

    lines = [f"# Python 版（{PYTHON_IMAGE}）と Go 版（{TARGET_IMAGE}）の比較", "",
             f"リクエスト {len(results['python'])} 件、違い {len(diffs)} 件（想定外 {len(unexpected)} 件）", ""]
    for label, d in diffs.items():
        lines.append(f"## {label}" + ("" if label in known else "（想定外）"))
        if label in known:
            lines.append(f"想定している違い: {known[label]}")
        for k, v in d.items():
            lines.append(f"- {k}: Python `{json.dumps(v['python'], ensure_ascii=False)[:400]}` / "
                         f"Go `{json.dumps(v['go'], ensure_ascii=False)[:400]}`")
        lines.append("")
    if gone:
        lines.append("## 違いがなくなったもの（compat_known_differences.json から消す）")
        lines += [f"- {label}" for label in gone]
    (OUT_DIR / "compat-diff.md").write_text("\n".join(lines))

    print(f"requests: {len(results['python'])}, differences: {len(diffs)} (expected {len(diffs) - len(unexpected)})")
    for label in unexpected:
        print(f"NG: unexpected difference: {label}: {json.dumps(diffs[label], ensure_ascii=False)[:600]}")
    for label in gone:
        print(f"NG: listed as a known difference but now the same: {label}")
    if unexpected or gone:
        return 1
    print("OK: the Go version answers like the Python version")
    return 0


if __name__ == "__main__":
    sys.exit(main())
