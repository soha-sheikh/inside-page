-- Demo terminology tags (ICD-10, ICD-11, SNOMED CT, LOINC) + inventory on charge master.
-- Values are representative demo rows aligned to international code systems, not full extracts.

ALTER TABLE service_catalog
    ADD COLUMN catalog_kind TEXT NOT NULL DEFAULT 'service',
    ADD COLUMN icd10_code TEXT,
    ADD COLUMN icd11_code TEXT,
    ADD COLUMN snomed_ct TEXT,
    ADD COLUMN loinc_code TEXT,
    ADD COLUMN stock_on_hand INT NOT NULL DEFAULT 0,
    ADD COLUMN default_unit TEXT NOT NULL DEFAULT 'each';

ALTER TABLE service_catalog
    ADD CONSTRAINT service_catalog_kind_check
    CHECK (catalog_kind IN ('service', 'medicine', 'lab', 'ward'));

ALTER TABLE service_catalog
    ADD CONSTRAINT service_catalog_stock_nonneg CHECK (stock_on_hand >= 0);

COMMENT ON COLUMN service_catalog.catalog_kind IS 'service: general charge; medicine: formulary item; lab: analysate/panel; ward: bed-day or placement.';
COMMENT ON COLUMN service_catalog.snomed_ct IS 'SNOMED CT conceptId (numeric) for drug or observable where applicable.';
COMMENT ON COLUMN service_catalog.loinc_code IS 'LOINC code for laboratory orders where applicable.';
COMMENT ON COLUMN service_catalog.icd10_code IS 'Related ICD-10-CM chapter/category for demo tagging (not a full terminology binding).';
COMMENT ON COLUMN service_catalog.icd11_code IS 'Related ICD-11 stem code for demo tagging.';

ALTER TABLE lab_orders
    ADD COLUMN service_catalog_id UUID REFERENCES service_catalog (id) ON DELETE SET NULL;

CREATE INDEX lab_orders_service_catalog_idx ON lab_orders (service_catalog_id) WHERE service_catalog_id IS NOT NULL;

ALTER TABLE pharmacy_orders
    ADD COLUMN service_catalog_id UUID REFERENCES service_catalog (id) ON DELETE SET NULL;

CREATE INDEX pharmacy_orders_service_catalog_idx ON pharmacy_orders (service_catalog_id) WHERE service_catalog_id IS NOT NULL;

-- Ward / placement pricing (per day or per session) for MAIN demo hospital
INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active, catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit)
SELECT t.id, h.id, v.code, v.name, v.price, TRUE, 'ward', v.icd10, v.icd11, v.snomed, NULL, v.stock, v.unit
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
CROSS JOIN (VALUES
  ('WARD-A-DAY', 'WARD-A — general ward bed day', 185000, 'Z51.5', 'QA02', '308540004', 120, 'day'),
  ('WARD-B-DAY', 'WARD-B — general ward bed day', 178000, 'Z51.5', 'QA02', '308540004', 96, 'day'),
  ('ICU-SD-DAY', 'ICU step-down bed day', 295000, 'J96.00', 'CB41', '309904009', 14, 'day'),
  ('ICU-CRIT-DAY', 'ICU critical care bed day', 420000, 'J96.01', 'CB41', '309904009', 8, 'day'),
  ('OT-MAIN-SESSION', 'Main OT suite — procedure session', 1250000, 'Z51.1', '8E00', '225399009', 6, 'session'),
  ('OT-MINOR-SESSION', 'Minor OT room — procedure session', 385000, 'Z51.1', '8E00', '225399009', 10, 'session')
) AS v(code, name, price, icd10, icd11, snomed, stock, unit)
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

-- Laboratory charge master (LOINC + SNOMED observable / procedure where useful)
INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active, catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit)
SELECT t.id, h.id, v.code, v.name, v.price, TRUE, 'lab', v.icd10, v.icd11, v.snomed, v.loinc, v.stock, v.unit
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
CROSS JOIN (VALUES
  ('LAB-CMP', 'Comprehensive metabolic panel', 65000, 'R79.9', '5C56', '166312007', '24323-8', 220, 'panel'),
  ('LAB-TSH', 'Thyroid stimulating hormone', 12000, 'E03.9', '5A00', '301880006', '3016-3', 600, 'test'),
  ('LAB-HBA1C', 'Glycated hemoglobin (HbA1c)', 18000, 'E11.65', '5A11', '43396009', '4548-4', 350, 'test'),
  ('LAB-GLU-F', 'Glucose fasting', 9000, 'R73.9', '5A51', '33747003', '1558-6', 800, 'test'),
  ('LAB-GLU-R', 'Glucose random', 9000, 'R73.9', '5A51', '33747003', '2345-7', 800, 'test'),
  ('LAB-LIPID', 'Lipid profile', 22000, 'E78.5', '5C80', '275972003', '57698-3', 260, 'panel'),
  ('LAB-PT-INR', 'PT / INR', 15000, 'R79.1', '5B15', '11713004', '5902-2', 300, 'test'),
  ('LAB-APTT', 'APTT', 14000, 'D68.9', '3B1Z', '118038008', '14979-9', 300, 'test'),
  ('LAB-CRP', 'C-reactive protein', 11000, 'R68.89', '5A70', '55235003', '1988-5', 500, 'test'),
  ('LAB-ESR', 'Erythrocyte sedimentation rate', 8000, 'R70.0', '5A70', '416838009', '4537-7', 400, 'test'),
  ('LAB-UA', 'Uric acid', 7000, 'E79.0', '5C90', '86228004', '3084-1', 450, 'test'),
  ('LAB-CREAT', 'Creatinine', 7000, 'N18.9', 'GB90', '113075003', '2160-0', 900, 'test'),
  ('LAB-BUN', 'Blood urea nitrogen', 7000, 'N18.9', 'GB90', '113075003', '3094-0', 900, 'test'),
  ('LAB-NA', 'Sodium', 5000, 'E87.1', '5C77', '104934005', '2951-2', 900, 'test'),
  ('LAB-K', 'Potassium', 5000, 'E87.6', '5C77', '59573005', '2823-3', 900, 'test'),
  ('LAB-TROP', 'High-sensitivity troponin I', 35000, 'R79.89', '5B12', '105000006', '10839-9', 200, 'test'),
  ('LAB-CKMB', 'CK-MB', 18000, 'I21.9', '5B10', '103356009', '13969-3', 150, 'test'),
  ('LAB-BNP', 'BNP', 28000, 'I50.9', '5B81', '423047008', '42637-9', 120, 'test'),
  ('LAB-D-DIM', 'D-dimer', 22000, 'R79.1', '3B1Z', '442139002', '48065-7', 200, 'test'),
  ('LAB-PROCAL', 'Procalcitonin', 45000, 'R68.89', '5A70', '419560004', '33959-8', 100, 'test'),
  ('LAB-BG-ABG', 'Arterial blood gas', 55000, 'J96.9', 'CB41', '252404004', '24336-0', 80, 'panel'),
  ('LAB-URINE-R', 'Urinalysis routine', 16000, 'N39.0', 'MF50', '395123002', '24357-6', 350, 'panel'),
  ('LAB-HIV-AGAB', 'HIV Ag/Ab combo', 25000, 'Z11.4', '1C62', '31676001', '75622-1', 200, 'test'),
  ('LAB-HBSAG', 'Hepatitis B surface antigen', 14000, 'Z11.59', '1F61', '395123002', '5195-3', 250, 'test'),
  ('LAB-HCV-AB', 'Hepatitis C antibody', 16000, 'Z11.59', '1F61', '314099009', '16128-1', 250, 'test'),
  ('LAB-VITD', '25-OH vitamin D', 20000, 'E55.9', '5A51', '418714003', '62292-8', 180, 'test'),
  ('LAB-FERR', 'Ferritin', 13000, 'E61.1', '5B81', '250436004', '2276-4', 220, 'test'),
  ('LAB-VBG', 'Venous blood gas', 42000, 'R79.89', 'CB41', '167000009', '2028-9', 90, 'panel')
) AS v(code, name, price, icd10, icd11, snomed, loinc, stock, unit)
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

-- Enrich rows created by earlier demo seeds (000007, 000011)
UPDATE service_catalog sc
SET catalog_kind = 'service',
    default_unit = 'each',
    stock_on_hand = 9999,
    icd10_code = COALESCE(sc.icd10_code, 'Z00.00'),
    icd11_code = COALESCE(sc.icd11_code, 'QA00')
FROM hospitals h
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.hospital_id = h.id AND h.code = 'MAIN' AND sc.code = 'OP-CONSULT';

UPDATE service_catalog sc
SET catalog_kind = 'ward',
    default_unit = 'day',
    stock_on_hand = 999,
    icd10_code = COALESCE(sc.icd10_code, 'Z51.5'),
    icd11_code = COALESCE(sc.icd11_code, 'QA02'),
    snomed_ct = COALESCE(sc.snomed_ct, '308540004')
FROM hospitals h
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.hospital_id = h.id AND h.code = 'MAIN' AND sc.code = 'BED-DAY';

UPDATE service_catalog sc
SET catalog_kind = 'lab',
    default_unit = 'panel',
    stock_on_hand = 400,
    loinc_code = '58410-2',
    snomed_ct = '26604007',
    icd10_code = 'R68.89',
    icd11_code = '5A70',
    name = 'Lab: Complete Blood Count (CBC)'
FROM hospitals h
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.hospital_id = h.id AND h.code = 'MAIN' AND sc.code = 'LAB-CBC';

UPDATE service_catalog sc
SET catalog_kind = 'lab',
    default_unit = 'panel',
    stock_on_hand = 180,
    loinc_code = '24325-3',
    snomed_ct = '26958001',
    icd10_code = 'R94.5',
    icd11_code = '5C58',
    name = 'Lab: Liver Function Panel (LFT)'
FROM hospitals h
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.hospital_id = h.id AND h.code = 'MAIN' AND sc.code = 'LAB-LFT';

UPDATE service_catalog sc
SET catalog_kind = CASE
        WHEN sc.code LIKE 'WARD-%' OR sc.code LIKE 'ICU-%' OR sc.code LIKE 'OT-%'
            OR sc.code IN ('WARD-DAY', 'ICU-DAY', 'ICU-SD-DAY', 'OT-MAJOR', 'OT-MINOR', 'ANAES-GEN', 'ANAES-REG')
        THEN 'ward'
        WHEN sc.code LIKE 'PHARM-%' THEN 'medicine'
        WHEN sc.code LIKE 'IMG-%' OR sc.code LIKE 'PKG-%' OR sc.code LIKE 'ER-%'
            OR sc.code LIKE 'NURSE-%' OR sc.code LIKE 'PHYSIO-%' OR sc.code LIKE 'DIET-%' OR sc.code LIKE 'BLOOD-%'
        THEN 'service'
        ELSE sc.catalog_kind
    END,
    default_unit = CASE
        WHEN sc.code LIKE '%DAY%' THEN 'day'
        WHEN sc.code LIKE 'OT-%' THEN 'session'
        ELSE COALESCE(NULLIF(sc.default_unit, ''), 'each')
    END,
    stock_on_hand = CASE
        WHEN sc.catalog_kind = 'medicine' THEN sc.stock_on_hand
        ELSE COALESCE(NULLIF(sc.stock_on_hand, 0), 500)
    END
FROM hospitals h
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.hospital_id = h.id AND h.code = 'MAIN'
  AND sc.code IN (
    'WARD-DAY', 'ICU-DAY', 'ICU-SD-DAY', 'OT-MAJOR', 'OT-MINOR',
    'ANAES-GEN', 'ANAES-REG', 'PHARM-IVAB', 'PHARM-ORAL', 'PHARM-HIGH',
    'IMG-XR', 'IMG-CT', 'IMG-MRI', 'PKG-PREOP', 'PKG-POSTOP',
    'ER-TRIAGE', 'NURSE-SPL', 'PHYSIO-SES', 'DIET-CONS', 'BLOOD-FFP'
  );

-- Formulary / pharmacy charge master (SNOMED CT clinical drug / product style codes — demo subset)
INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, active, catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit)
SELECT t.id, h.id, v.code, v.name, v.price, TRUE, 'medicine', v.icd10, v.icd11, v.snomed, NULL, v.stock, v.unit
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
CROSS JOIN (VALUES
  ('RX-PARA500', 'Paracetamol 500 mg tablet', 350, 'R50.9', '1G44', '387517004', 24000, 'tablet'),
  ('RX-PARA-SUSP', 'Paracetamol 120mg/5ml suspension', 480, 'R50.9', '1G44', '387517004', 180, 'bottle'),
  ('RX-IBU400', 'Ibuprofen 400 mg tablet', 520, 'M25.50', 'ME93', '387207008', 16000, 'tablet'),
  ('RX-AMOX500', 'Amoxicillin 500 mg capsule', 880, 'J06.9', '1D80', '27658006', 9000, 'capsule'),
  ('RX-AZITH250', 'Azithromycin 250 mg tablet', 1450, 'J20.9', '1D82', '387106004', 4000, 'tablet'),
  ('RX-MET500', 'Metformin 500 mg tablet', 620, 'E11.9', '5A11', '372567009', 20000, 'tablet'),
  ('RX-MET850', 'Metformin 850 mg tablet', 720, 'E11.9', '5A11', '372567009', 12000, 'tablet'),
  ('RX-GLIM2', 'Glimepiride 2 mg tablet', 950, 'E11.9', '5A11', '386864001', 5000, 'tablet'),
  ('RX-OMEP20', 'Omeprazole 20 mg capsule', 780, 'K21.9', 'DA42', '387506000', 11000, 'capsule'),
  ('RX-PANT40', 'Pantoprazole 40 mg tablet', 1120, 'K21.9', 'DA42', '387174001', 8000, 'tablet'),
  ('RX-ATOR10', 'Atorvastatin 10 mg tablet', 890, 'E78.5', '5C80', '108537001', 7000, 'tablet'),
  ('RX-ATOR20', 'Atorvastatin 20 mg tablet', 1250, 'E78.5', '5C80', '108537001', 6000, 'tablet'),
  ('RX-ASPL75', 'Aspirin 75 mg tablet', 290, 'I25.10', 'BA00', '387458008', 30000, 'tablet'),
  ('RX-CLOP75', 'Clopidogrel 75 mg tablet', 1850, 'I25.10', 'BA00', '387458008', 5500, 'tablet'),
  ('RX-LOS50', 'Losartan 50 mg tablet', 980, 'I10', 'BA00', '386864001', 6500, 'tablet'),
  ('RX-AMLO5', 'Amlodipine 5 mg tablet', 720, 'I10', 'BA00', '386864001', 9000, 'tablet'),
  ('RX-BIS2-5', 'Bisoprolol 2.5 mg tablet', 840, 'I50.9', '5B81', '386864001', 4500, 'tablet'),
  ('RX-FURO40', 'Furosemide 40 mg tablet', 410, 'I50.9', '5B81', '387000009', 8000, 'tablet'),
  ('RX-SALB-INH', 'Salbutamol metered-dose inhaler', 2200, 'J45.9', 'CA23', '326711006', 600, 'inhaler'),
  ('RX-BUD-INH', 'Budesonide DPI 200 mcg', 2850, 'J45.9', 'CA23', '108564008', 450, 'inhaler'),
  ('RX-MONT10', 'Montelukast 10 mg tablet', 1680, 'J45.9', 'CA23', '387106004', 3200, 'tablet'),
  ('RX-CETZ10', 'Cetirizine 10 mg tablet', 360, 'T78.4', '4A85', '387517004', 15000, 'tablet'),
  ('RX-DOMP10', 'Domperidone 10 mg tablet', 520, 'K59.0', 'DD90', '387000009', 7000, 'tablet'),
  ('RX-OND4', 'Ondansetron 4 mg ODT', 1250, 'R11.2', '1A00', '372897005', 4000, 'tablet'),
  ('RX-DICL50', 'Diclofenac 50 mg tablet', 480, 'M25.50', 'ME93', '387207008', 10000, 'tablet'),
  ('RX-TRAM50', 'Tramadol 50 mg capsule', 920, 'M79.3', 'ME93', '387517004', 2500, 'capsule'),
  ('RX-MORF10', 'Morphine sulfate 10 mg tablet (controlled)', 1850, 'R52.9', '1D45', '373529000', 800, 'tablet'),
  ('RX-DIAZ5', 'Diazepam 5 mg tablet (controlled)', 650, 'F41.9', '6B80', '387517004', 1200, 'tablet'),
  ('RX-LEV500', 'Levetiracetam 500 mg tablet', 2150, 'G40.909', '8A60', '387517004', 2200, 'tablet'),
  ('RX-PREG75', 'Pregabalin 75 mg capsule', 2450, 'G89.29', '8A80', '387517004', 1800, 'capsule'),
  ('RX-SERTR50', 'Sertraline 50 mg tablet', 1120, 'F32.9', '6A70', '387517004', 3500, 'tablet'),
  ('RX-INS-GLAR', 'Insulin glargine 100 IU/ml penfill', 4850, 'E11.9', '5A11', '411530001', 900, 'penfill'),
  ('RX-INS-NPH', 'Isophane insulin (NPH) 100 IU', 3200, 'E11.9', '5A11', '411530001', 700, 'vial'),
  ('RX-VANC1G', 'Vancomycin 1 g IV infusion', 12500, 'A41.9', '1D47', '387517004', 240, 'vial'),
  ('RX-MERO1G', 'Meropenem 1 g IV', 18500, 'A41.9', '1D47', '387517004', 180, 'vial'),
  ('RX-PIP-TAZ', 'Piperacillin-tazobactam 4.5 g IV', 14200, 'A41.9', '1D47', '387517004', 200, 'vial'),
  ('RX-CEF1G', 'Ceftriaxone 1 g IV', 9800, 'J18.9', '1D80', '387517004', 400, 'vial'),
  ('RX-LEVO500', 'Levofloxacin 500 mg tablet', 1650, 'J18.9', '1D80', '387106004', 3000, 'tablet'),
  ('RX-METRO400', 'Metronidazole 400 mg tablet', 720, 'A04.5', '1D47', '387106004', 5000, 'tablet'),
  ('RX-FLUCON150', 'Fluconazole 150 mg capsule', 890, 'B37.9', '1F23', '387106004', 1600, 'capsule'),
  ('RX-ACYC400', 'Acyclovir 400 mg tablet', 1120, 'B00.9', '1F00', '387106004', 2200, 'tablet'),
  ('RX-OXYT', 'Oxytocin 5 IU/ml ampoule', 650, 'O80', 'JA60', '387000009', 500, 'ampoule'),
  ('RX-MISO200', 'Misoprostol 200 mcg tablet', 480, 'O80', 'JA60', '387106004', 800, 'tablet'),
  ('RX-FOL5', 'Folic acid 5 mg tablet', 220, 'D52.9', '3A00', '387517004', 20000, 'tablet'),
  ('RX-FER-SUC', 'Iron sucrose 100 mg infusion', 4200, 'D50.9', '3A00', '387000009', 350, 'vial'),
  ('RX-CAL-D', 'Calcium + vitamin D3 tablet', 580, 'M81.0', 'FB32', '418714003', 9000, 'tablet'),
  ('RX-DEXA4', 'Dexamethasone 4 mg tablet', 380, 'R50.9', '1G44', '387517004', 6000, 'tablet'),
  ('RX-PRED20', 'Prednisolone 20 mg tablet', 520, 'M35.9', '4A44', '387517004', 4000, 'tablet'),
  ('RX-NIFED-LA', 'Nifedipine LA 30 mg tablet', 890, 'I10', 'BA00', '386864001', 5000, 'tablet')
) AS v(code, name, price, icd10, icd11, snomed, stock, unit)
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;
