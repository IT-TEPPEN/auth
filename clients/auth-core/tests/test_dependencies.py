import ast
from pathlib import Path

import teppen_auth_core


def test_knows_no_framework_and_no_driver():
    """An app gets this package with its own framework, and the driver of its own key store, only."""
    imported = set()
    for file in Path(teppen_auth_core.__file__).parent.glob("*.py"):
        for node in ast.walk(ast.parse(file.read_text(encoding="utf-8"))):
            if isinstance(node, ast.Import):
                imported |= {name.name.split(".")[0] for name in node.names}
            elif isinstance(node, ast.ImportFrom) and node.level == 0:
                imported.add(node.module.split(".")[0])
    assert not imported & {
        "boto3",
        "botocore",
        "dash",
        "django",
        "fastapi",
        "fastauth",
        "flask",
        "psycopg",
        "psycopg2",
        "sqlalchemy",
        "starlette",
        "teppen_flask_auth",
        "werkzeug",
    }
