UPDATE users SET role = 'staff' WHERE role IN ('doctor', 'nurse', 'pharmacy', 'board');

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
    ADD CONSTRAINT users_role_check CHECK (role IN ('user', 'admin', 'staff', 'billing', 'lab'));
