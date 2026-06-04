-- Demo login accounts (password for all: DemoHospital123!)
-- Use only on non-production databases.

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000001'::uuid,
    'admin@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'admin'
) ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000002'::uuid,
    'staff@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'staff'
) ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000003'::uuid,
    'billing@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'billing'
) ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000004'::uuid,
    'lab@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'lab'
) ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000005'::uuid,
    'patient@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'user'
) ON CONFLICT (email) DO NOTHING;
