import importlib
import os
import tempfile
from dataclasses import dataclass
from pathlib import Path
from typing import Callable, Optional, Union


@dataclass(frozen=True)
class KeyStore:
    """Where the app keeps its private key: one text, a secret, that write replaces as a whole.

    read returns None until the first write. Every process of the app uses the same place.
    """

    read: Callable[[], Optional[str]]
    write: Callable[[str], None]


def file_key_store(path: Union[str, Path]) -> KeyStore:
    file = Path(path)

    def read() -> Optional[str]:
        try:
            return file.read_text(encoding="utf-8")
        except FileNotFoundError:
            return None

    def write(text: str) -> None:
        if not file.parent.exists():
            file.parent.mkdir(parents=True, mode=0o700)
            (file.parent / ".gitignore").write_text("*\n")  # a secret stays out of the repository
        # Renamed into place, so that a reader never sees half of it. mkstemp: only the owner reads it.
        fd, temporary = tempfile.mkstemp(dir=file.parent, prefix=file.name)
        try:
            with os.fdopen(fd, "w", encoding="utf-8") as f:
                f.write(text)
            os.replace(temporary, file)
        except BaseException:
            os.unlink(temporary)
            raise

    return KeyStore(read=read, write=write)


def import_key_store(target: str) -> KeyStore:
    """target is AUTH_KEY_STORE."""
    module, _, variable = target.partition(":")
    if not module or not variable:
        raise Exception(f"環境変数 AUTH_KEY_STORE は「モジュール:変数」の形にしてください: {target}")
    found = getattr(importlib.import_module(module), variable, None)
    if not isinstance(found, KeyStore):
        raise Exception(f"環境変数 AUTH_KEY_STORE の変数が、KeyStore ではないか、ありません: {target}")
    return found
