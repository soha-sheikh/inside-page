-- Department-style roles for full-hospital demo (doctor, nurse, pharmacy, board).

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
    ADD CONSTRAINT users_role_check CHECK (role IN (
        'user', 'admin', 'staff', 'billing', 'lab',
        'doctor', 'nurse', 'pharmacy', 'board'
    ));

COMMENT ON COLUMN users.role IS
    'user: patient; admin: full; staff: front desk; billing: revenue; lab: results; doctor: clinical; nurse: bedside; pharmacy: dispensing; board: read-mostly oversight demo.';
