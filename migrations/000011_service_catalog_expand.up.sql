-- Rich hospital charge master for demo MAIN (wards, ICU, OT, pharmacy, imaging, packages).

INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active)
SELECT t.id, h.id, v.code, v.name, v.price, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
CROSS JOIN (VALUES
  ('WARD-DAY', 'IPD ward day charge', 185000),
  ('ICU-DAY', 'ICU bed day (critical)', 420000),
  ('ICU-SD-DAY', 'ICU step-down bed day', 295000),
  ('OT-MAJOR', 'OT major procedure suite fee', 1250000),
  ('OT-MINOR', 'OT minor procedure room fee', 385000),
  ('ANAES-GEN', 'General anaesthesia', 520000),
  ('ANAES-REG', 'Regional anaesthesia', 310000),
  ('PHARM-IVAB', 'IV antibiotic preparation & admin', 18500),
  ('PHARM-ORAL', 'Oral medication dispensing (per course)', 12000),
  ('PHARM-HIGH', 'High-cost specialty medication surcharge', 95000),
  ('IMG-XR', 'Radiology: plain X-ray (per study)', 22000),
  ('IMG-CT', 'Radiology: CT scan (single region)', 890000),
  ('IMG-MRI', 'Radiology: MRI (single region)', 1450000),
  ('PKG-PREOP', 'Pre-operative assessment package', 175000),
  ('PKG-POSTOP', 'Post-operative monitoring package (24h)', 240000),
  ('ER-TRIAGE', 'Emergency triage & stabilisation', 15000),
  ('NURSE-SPL', 'Specialist nursing procedure', 45000),
  ('PHYSIO-SES', 'Physiotherapy session', 35000),
  ('DIET-CONS', 'Clinical dietetics consultation', 28000),
  ('BLOOD-FFP', 'Blood product: FFP unit', 180000)
) AS v(code, name, price)
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;
