URL_1 = "https://pre1.site.com"
URL_2 = "https://pre2.web.com"


def without_secret(key: dict) -> dict:
    """作成時レスポンスから、一覧・詳細では返らない access_key を除く。"""
    return {k: v for k, v in key.items() if k != "access_key"}


def by_id(items: list[dict]) -> dict[str, dict]:
    return {i["id"]: i for i in items}


# Fields of a user response since 1.0 (ported from the Python version).
ORIGINAL_USER_FIELDS = frozenset({
    "id", "email", "employee_num", "name", "last_name", "first_name",
    "phs_number", "is_admin", "organization_id", "organization_name",
})


def original_user_fields(user: dict) -> dict:
    """Keeps only ORIGINAL_USER_FIELDS of a user response.

    Adding a field is a minor change (e.g. status, ADR-013), so the tests ignore added fields.
    A missing or changed original field still fails the comparison with the expected dict.
    """
    return {k: v for k, v in user.items() if k in ORIGINAL_USER_FIELDS}
