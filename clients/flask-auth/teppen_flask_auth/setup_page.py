from flask import Blueprint, Flask
from teppen_auth_core import CallerApiTokens, KeyStore, SetupPage, SystemUserTokens, registered_app_from_environment

from .web import view

NAME = "teppen_auth_setup"
SYSTEM_USER_TOKENS = "teppen_auth_system_user_tokens"


def add_auth_setup(app: Flask, key_store: KeyStore) -> None:
    """Adds /auth-setup, which shows whether the app is approved, and /auth-setup/jwks.json, from which
    the auth app takes the key when an owner requests the approval. An approved app
    can use ApiAuth, and those another app calls for have tokens for the next API too."""
    registered = registered_app_from_environment(key_store)
    blueprint = Blueprint(NAME, __name__)
    for route in SetupPage(registered).routes():
        name = route.path.rsplit("/", 1)[1].replace(".", "_")
        blueprint.add_url_rule(route.path, endpoint=name, view_func=view(route.answer), methods=[route.method])
    app.register_blueprint(blueprint)
    app.extensions[NAME] = CallerApiTokens(registered)
    app.extensions[SYSTEM_USER_TOKENS] = SystemUserTokens(registered)
