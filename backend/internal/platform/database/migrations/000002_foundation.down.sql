DROP TABLE audit_log;
DROP FUNCTION audit_log_reject_change();
DROP TABLE offices;
DROP TABLE user_areas;
DROP TABLE areas;
DROP TABLE login_failures;
DROP TABLE sessions;
DROP TABLE users;

CREATE TABLE app_info (
    key        text PRIMARY KEY,
    value      text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO app_info (key, value) VALUES ('schema_baseline', '1');
