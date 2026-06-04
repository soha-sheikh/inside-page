-- Demo RBAC: hospital operational roles (JWT claim `role`, mirrored on users.role).

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
    ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin', 'staff', 'billing', 'lab'));

COMMENT ON COLUMN users.role IS 'user: patient self-service; admin: full; staff: front desk/clinical ops; billing: invoices/cash; lab: result entry. Example: UPDATE users SET role = ''billing'' WHERE email = ''...'';';
