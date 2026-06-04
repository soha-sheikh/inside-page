-- Same password as other demo accounts: DemoHospital123!

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000010'::uuid,
    'doctor@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'doctor'
) ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000011'::uuid,
    'nurse@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'nurse'
) ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000012'::uuid,
    'pharmacy@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'pharmacy'
) ON CONFLICT (email) DO NOTHING;

INSERT INTO users (id, email, password_hash, role)
VALUES (
    'a2000000-0000-4000-8000-000000000013'::uuid,
    'board@demo.local',
    crypt('DemoHospital123!', gen_salt('bf')),
    'board'
) ON CONFLICT (email) DO NOTHING;
