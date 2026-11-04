-- Safety net for the system user name rule: names are unique among all system users,
-- deleted ones included (as in the Python version).
CREATE UNIQUE INDEX system_users_name_key ON system_users (name);
