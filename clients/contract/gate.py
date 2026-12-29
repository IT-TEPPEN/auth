import json
import threading
import time
from dataclasses import dataclass
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from typing import Callable, Dict, List, Mapping, Optional
from urllib.parse import parse_qs, urlsplit

import requests
from cryptography.hazmat.primitives.asymmetric import rsa
from jwt.algorithms import RSAAlgorithm

_NOT_PASSED_ON = {"connection", "content-encoding", "content-length", "date", "server", "transfer-encoding"}


@dataclass(frozen=True)
class _Answer:
    status: int
    headers: Mapping[str, str]
    body: bytes


class Gate:
    """Stands in front of the auth app at the auth app's own URL: counts what the app asks, and can
    be shut or change the answers. The tests can sign as the auth app: its keys have one of theirs."""

    KEY_ID = "of-the-tests"

    def __init__(self) -> None:
        self.key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
        self.times_asked_for_keys = 0
        self.shut = False
        self.shut_path = ""  # one that gives no answer while the others do
        self.slow_path = ""  # one whose answer takes a second to come back
        # Changes the answer of /oauth2/token to a code.
        self.change_tokens: Optional[Callable[[Dict[str, object]], Dict[str, object]]] = None
        self.other_person: Optional[str] = None  # whom /oauth2/userinfo is about instead
        self.tokens: List[Dict[str, object]] = []  # the auth app's answers, before the change
        self.refreshes = 0
        self.refresh_tokens: List[str] = []  # as the app sent them
        self.exchanged: List[str] = []  # the API of each token exchange
        self._behind = ""
        self._lock = threading.Lock()
        self._server = ThreadingHTTPServer(("127.0.0.1", 0), self._handler())
        self.url = f"http://127.0.0.1:{self._server.server_port}"

    def open_to(self, auth_app_url: str) -> None:
        self._behind = auth_app_url
        threading.Thread(target=self._server.serve_forever, daemon=True).start()

    def close(self) -> None:
        self._server.shutdown()
        self._server.server_close()

    def reset(self) -> None:
        self.slow_path, self.other_person = "", None
        self.shut, self.shut_path, self.change_tokens = False, "", None
        self.tokens, self.refreshes, self.refresh_tokens, self.times_asked_for_keys = [], 0, [], 0
        self.exchanged = []

    def _pass(self, method: str, target: str, headers: Dict[str, str], body: bytes) -> _Answer:
        form = parse_qs(body.decode()) if urlsplit(target).path == "/oauth2/token" else {}
        if form.get("grant_type") == ["refresh_token"]:
            with self._lock:
                self.refreshes += 1
                self.refresh_tokens += form["refresh_token"]
        self.exchanged += form.get("resource", []) if "subject_token" in form else []
        res = requests.request(
            method, f"{self._behind}{target}", headers=headers, data=body, allow_redirects=False, timeout=20
        )
        if form.get("grant_type") == ["authorization_code"] and res.ok:
            self.tokens.append(res.json())
            if self.change_tokens is not None:
                return _Answer(res.status_code, res.raw.headers, json.dumps(self.change_tokens(res.json())).encode())
        if urlsplit(target).path == "/oauth2/userinfo" and res.ok and self.other_person is not None:
            changed = {**res.json(), "sub": self.other_person}
            return _Answer(res.status_code, res.raw.headers, json.dumps(changed).encode())
        if urlsplit(target).path == "/.well-known/jwks.json" and res.ok:
            self.times_asked_for_keys += 1
            jwk = json.loads(RSAAlgorithm.to_jwk(self.key.public_key()))
            ours = {"kty": "RSA", "n": jwk["n"], "e": jwk["e"], "kid": self.KEY_ID, "alg": "RS256", "use": "sig"}
            keys = {"keys": [*res.json()["keys"], ours]}
            return _Answer(res.status_code, res.raw.headers, json.dumps(keys).encode())
        return _Answer(res.status_code, res.raw.headers, res.content)

    def _handler(gate) -> type:
        class Handler(BaseHTTPRequestHandler):
            def _answer(self) -> None:
                body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
                if gate.shut or urlsplit(self.path).path == gate.shut_path:
                    self.close_connection = True  # no answer at all
                    return
                headers = {k: v for k, v in self.headers.items() if k.lower() not in ("host", "connection")}
                res = gate._pass(self.command, self.path, headers, body)
                if urlsplit(self.path).path == gate.slow_path:
                    time.sleep(1)
                self.send_response(res.status)
                for name, value in res.headers.items():
                    if name.lower() not in _NOT_PASSED_ON:
                        self.send_header(name, value)
                self.send_header("Content-Length", str(len(res.body)))
                self.end_headers()
                self.wfile.write(res.body)

            do_GET = do_POST = do_PATCH = do_DELETE = _answer

            def log_message(self, *_: object) -> None:
                pass

        return Handler
