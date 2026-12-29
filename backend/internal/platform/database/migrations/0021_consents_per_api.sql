-- rollback-to: 0009_standard_signing_keys
-- ADR-026 §5: what a person allowed an app of other apps' APIs. The auth app's own scopes stay in
-- consents.scopes, where the version before this one reads them.
CREATE TABLE consent_api_scopes (
    app_id  text   NOT NULL,
    user_id bigint NOT NULL,
    api_id  text   NOT NULL REFERENCES apis (id) ON DELETE CASCADE,
    scope   text   NOT NULL,
    PRIMARY KEY (app_id, user_id, api_id, scope),
    FOREIGN KEY (app_id, user_id) REFERENCES consents (app_id, user_id) ON DELETE CASCADE
);
