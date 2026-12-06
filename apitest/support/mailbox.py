"""Mailpit の API を使って、API が送信したメールを読む。"""

from __future__ import annotations

import re
import time
from dataclasses import dataclass

import requests


@dataclass(frozen=True)
class Mail:
    to: list[str]
    subject: str
    text: str

    def link_code(self) -> str:
        """本文中のリンクに含まれる code パラメータを取り出す。"""
        match = re.search(r"[?&]code=([A-Za-z0-9]+)", self.text)
        assert match, f"メール本文にコード付きのリンクがありません:\n{self.text}"
        return match.group(1)

    def validation_code(self) -> str:
        """メールアドレス検証メールの「コード: [123456]」を取り出す。"""
        match = re.search(r"\[(\d{6})\]", self.text)
        assert match, f"メール本文に6桁のコードがありません:\n{self.text}"
        return match.group(1)


class Mailbox:
    def __init__(self, base_url: str):
        self.base_url = base_url

    def wait_until_ready(self, timeout: float) -> None:
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            try:
                if requests.get(f"{self.base_url}/api/v1/info", timeout=2).ok:
                    return
            except requests.RequestException:
                pass
            time.sleep(0.3)
        raise RuntimeError("Mailpit が起動しませんでした。")

    def messages_to(self, address: str) -> list[Mail]:
        """宛先が address のメールを新しい順に返す。"""
        res = requests.get(
            f"{self.base_url}/api/v1/search",
            params={"query": f'to:"{address}"'},
            timeout=5,
        )
        res.raise_for_status()
        mails = []
        for summary in res.json().get("messages", []):
            detail = requests.get(
                f"{self.base_url}/api/v1/message/{summary['ID']}", timeout=5
            )
            detail.raise_for_status()
            body = detail.json()
            mails.append(
                Mail(
                    to=[a["Address"] for a in body.get("To", [])],
                    subject=body.get("Subject", ""),
                    text=body.get("Text", ""),
                )
            )
        return mails

    def wait_for(
        self,
        address: str,
        subject_contains: str = "",
        count: int = 1,
        timeout: float = 10,
    ) -> Mail:
        """条件に合うメールが count 通以上届くまで待ち、最新の1通を返す。"""
        deadline = time.monotonic() + timeout
        while True:
            mails = [m for m in self.messages_to(address) if subject_contains in m.subject]
            if len(mails) >= count:
                return mails[0]
            if time.monotonic() > deadline:
                raise AssertionError(
                    f"{address} 宛てのメール（件名に「{subject_contains}」を含む）が"
                    f" {timeout} 秒以内に {count} 通届きませんでした。"
                    f" 届いたメール: {[m.subject for m in self.messages_to(address)]}"
                )
            time.sleep(0.2)
