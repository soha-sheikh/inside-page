DELETE FROM service_catalog sc
USING tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE sc.hospital_id = h.id
  AND t.slug = 'demo'
  AND sc.code IN (
    'WARD-DAY', 'ICU-DAY', 'ICU-SD-DAY', 'OT-MAJOR', 'OT-MINOR',
    'ANAES-GEN', 'ANAES-REG', 'PHARM-IVAB', 'PHARM-ORAL', 'PHARM-HIGH',
    'IMG-XR', 'IMG-CT', 'IMG-MRI', 'PKG-PREOP', 'PKG-POSTOP',
    'ER-TRIAGE', 'NURSE-SPL', 'PHYSIO-SES', 'DIET-CONS', 'BLOOD-FFP'
);
