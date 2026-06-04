ALTER TABLE users
    ADD COLUMN role TEXT NOT NULL DEFAULT 'user';

ALTER TABLE users
    ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'));

COMMENT ON COLUMN users.role IS 'Application role; additional values added in migration 000004_platform_roles.';
