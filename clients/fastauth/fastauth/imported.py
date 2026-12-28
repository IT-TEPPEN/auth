import importlib
from typing import Type, TypeVar

T = TypeVar("T")


def import_variable(setting: str, target: str, kind: Type[T]) -> T:
    """target is the value of setting, an environment variable: module:variable."""
    module, _, variable = target.partition(":")
    if not module or not variable:
        raise Exception(f"環境変数 {setting} は「モジュール:変数」の形にしてください: {target}")
    found = getattr(importlib.import_module(module), variable, None)
    if not isinstance(found, kind):
        raise Exception(f"環境変数 {setting} の変数が、{kind.__name__} ではないか、ありません: {target}")
    return found
