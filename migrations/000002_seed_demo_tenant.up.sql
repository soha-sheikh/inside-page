INSERT INTO tenants (slug, name)
VALUES ('demo', 'UnifiedCare Hospitals — Demo Workspace')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO org_units (tenant_id, name, path)
SELECT id, 'South Region Command Centre', 'demo.main'
FROM tenants
WHERE slug = 'demo'
ON CONFLICT (tenant_id, path) DO NOTHING;
