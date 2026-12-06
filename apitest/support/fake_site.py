"""OGP 取得のテストに使う、偽の Web サイトのコンテナ。

API と同じネットワーク上で `http://ogp-site/` として見える。
`/` と `/ok/...` は OGP のメタタグを含む HTML を返し、それ以外のパスは 404 を返す。
"""

from __future__ import annotations

import os
import time

import requests
from testcontainers.core.container import DockerContainer
from testcontainers.core.network import Network

FAKE_SITE_IMAGE = os.getenv("FAKE_SITE_IMAGE", "python:3.12-alpine")
ALIAS = "ogp-site"

OGP = {
    "title": "サンプルタイトル",
    "description": "ウェブサイトです。",
    "site_name": "sample site",
    "image": "http://localhost/sample.jpg",
}

_SERVER = """
import http.server
HTML = '''<html><head>
<meta property="og:title" content="{title}">
<meta property="og:description" content="{description}">
<meta property="og:site_name" content="{site_name}">
<meta property="og:image" content="{image}">
</head><body>ok</body></html>'''.encode()

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/" or self.path.startswith("/ok/"):
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.end_headers()
            self.wfile.write(HTML)
        else:
            self.send_response(404)
            self.end_headers()

http.server.ThreadingHTTPServer(("", 80), Handler).serve_forever()
""".format(**OGP)


class FakeSite:
    def __init__(self, network: Network):
        self._container = (
            DockerContainer(FAKE_SITE_IMAGE)
            .with_network(network)
            .with_network_aliases(ALIAS)
            .with_exposed_ports(80)
            .with_command(["python", "-c", _SERVER])
        )
        self.internal_url = f"http://{ALIAS}"  # API から見た URL

    def start(self) -> "FakeSite":
        self._container.start()
        host = self._container.get_container_host_ip()
        url = f"http://{'127.0.0.1' if host == 'localhost' else host}:{self._container.get_exposed_port(80)}/"
        deadline = time.monotonic() + 30
        while time.monotonic() < deadline:
            try:
                if requests.get(url, timeout=2).ok:
                    return self
            except requests.RequestException:
                pass
            time.sleep(0.3)
        raise RuntimeError("偽サイトのコンテナが起動しませんでした。")

    def stop(self) -> None:
        self._container.stop()
