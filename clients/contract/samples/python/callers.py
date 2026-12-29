from teppen_auth_core import Person


def show(who):
    is_person = isinstance(who, Person)
    return {
        "client_id": who.client_id,
        "user_id": who.id if is_person else None,
        "system_user_id": None if is_person else who.id,
        "scopes": list(who.scopes),
        "jti": who.jti,
    }
