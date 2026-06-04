-- Hospital-scoped dynamic RBAC: custom roles, permission grants, user assignments.
-- Complements fixed JWT platform roles; effective access = JWT role OR granted permission at this hospital.

CREATE TABLE hospital_rbac_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    slug TEXT NOT NULL,
    description TEXT,
    is_system BOOLEAN NOT NULL DEFAULT false,
    active BOOLEAN NOT NULL DEFAULT true,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, slug)
);

CREATE INDEX hospital_rbac_roles_hospital_active_idx
    ON hospital_rbac_roles (hospital_id) WHERE active = true AND deleted_at IS NULL;

CREATE TABLE hospital_rbac_grants (
    role_id UUID NOT NULL REFERENCES hospital_rbac_roles (id) ON DELETE CASCADE,
    permission_key TEXT NOT NULL,
    PRIMARY KEY (role_id, permission_key)
);

CREATE TABLE hospital_rbac_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    auth_user_id UUID NOT NULL,
    role_id UUID NOT NULL REFERENCES hospital_rbac_roles (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, auth_user_id, role_id)
);

CREATE INDEX hospital_rbac_assignments_lookup_idx
    ON hospital_rbac_assignments (tenant_id, hospital_id, auth_user_id);

-- --- Demo seed: hospital master role on MAIN + grants + platform admin assignment ---
INSERT INTO hospital_rbac_roles (tenant_id, hospital_id, name, slug, description, is_system, active)
SELECT t.id, h.id,
       'Hospital master administrator',
       'hospital_master',
       'Full operational access at this site and can manage roles and user assignments.',
       true,
       true
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, slug) DO NOTHING;

INSERT INTO hospital_rbac_grants (role_id, permission_key)
SELECT r.id, v.perm
FROM hospital_rbac_roles r
CROSS JOIN (VALUES
    ('core.hospital_staff'),
    ('core.billing_desk'),
    ('core.lab_desk'),
    ('core.pharmacy_desk'),
    ('core.rbac_manage')
) AS v(perm)
WHERE r.slug = 'hospital_master' AND r.is_system = true
  AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = r.tenant_id AND t.slug = 'demo')
  AND NOT EXISTS (
      SELECT 1 FROM hospital_rbac_grants g
      WHERE g.role_id = r.id AND g.permission_key = v.perm
  );

INSERT INTO hospital_rbac_assignments (tenant_id, hospital_id, auth_user_id, role_id)
SELECT r.tenant_id, r.hospital_id, 'a2000000-0000-4000-8000-000000000001'::uuid, r.id
FROM hospital_rbac_roles r
WHERE r.slug = 'hospital_master' AND r.is_system = true
  AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = r.tenant_id AND t.slug = 'demo')
ON CONFLICT (hospital_id, auth_user_id, role_id) DO NOTHING;
