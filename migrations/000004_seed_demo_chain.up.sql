INSERT INTO hospital_chains (tenant_id, slug, name)
SELECT id, 'demo-chain', 'UnifiedCare Multi-Specialty Network'
FROM tenants
WHERE slug = 'demo'
ON CONFLICT (tenant_id, slug) DO NOTHING;

INSERT INTO hospitals (chain_id, name, code)
SELECT hc.id, 'UnifiedCare Institute — Bengaluru Central Campus', 'MAIN'
FROM hospital_chains hc
JOIN tenants t ON t.id = hc.tenant_id
WHERE t.slug = 'demo' AND hc.slug = 'demo-chain'
ON CONFLICT (chain_id, code) DO NOTHING;

INSERT INTO hospitals (chain_id, name, code)
SELECT hc.id, 'UnifiedCare Clinic — Whitefield OPD & Day Surgery', 'WHITE'
FROM hospital_chains hc
JOIN tenants t ON t.id = hc.tenant_id
WHERE t.slug = 'demo' AND hc.slug = 'demo-chain'
ON CONFLICT (chain_id, code) DO NOTHING;
