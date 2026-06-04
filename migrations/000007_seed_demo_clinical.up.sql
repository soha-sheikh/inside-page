-- Demo billable services + lab panels for the seeded demo hospital (tenant slug demo, chain demo-chain, hospital MAIN — UnifiedCare Bengaluru Central).

INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active)
SELECT t.id, h.id, 'OP-CONSULT', 'OPD Consultation', 35000, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active)
SELECT t.id, h.id, 'BED-DAY', 'IPD Bed per day', 250000, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active)
SELECT t.id, h.id, 'LAB-CBC', 'Lab: Complete Blood Count', 45000, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active)
SELECT t.id, h.id, 'LAB-LFT', 'Lab: Liver Function Panel', 62000, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;
