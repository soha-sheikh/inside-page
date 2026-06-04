DELETE FROM service_catalog
WHERE code IN ('OP-CONSULT', 'BED-DAY', 'LAB-CBC', 'LAB-LFT')
  AND hospital_id IN (
    SELECT h.id
    FROM hospitals h
    JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.slug = 'demo-chain'
    JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
  );
