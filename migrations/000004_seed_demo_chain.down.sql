DELETE FROM hospitals h
USING hospital_chains hc, tenants t
WHERE h.chain_id = hc.id AND hc.tenant_id = t.id AND t.slug = 'demo' AND hc.slug = 'demo-chain';

DELETE FROM hospital_chains hc
USING tenants t
WHERE hc.tenant_id = t.id AND t.slug = 'demo' AND hc.slug = 'demo-chain';
