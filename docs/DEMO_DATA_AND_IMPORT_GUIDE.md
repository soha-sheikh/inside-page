# Demo hospital names and bulk import (plain-language guide)

## Demo data you will see in the database

After migrations run, the **sandbox tenant** uses readable labels (technical IDs such as `demo` / `MAIN` stay the same so APIs keep working):

| What | Display name |
|------|----------------|
| Tenant | **UnifiedCare Hospitals — Demo Workspace** |
| Organisation unit | **South Region Command Centre** |
| Chain (network) | **UnifiedCare Multi-Specialty Network** |
| Main campus hospital | **UnifiedCare Institute — Bengaluru Central Campus** (code `MAIN`) |
| Second site | **UnifiedCare Clinic — Whitefield OPD & Day Surgery** (code `WHITE`) |

Sample patients use MRNs like `DEMO-1001` … `DEMO-1005` with names such as **Meera Krishnan**, **Arjun Malhotra**, **Venkatesh Iyer**, **Kavitha Sundaram**, **Rohan Deshpande**.

If your database was created **before** these labels existed, run migrations through **`000016_demo_branding.up.sql`** so existing rows get updated without wiping data.

---

## “What is curl?” (non-technical explanation)

**curl** is a small command-line tool that sends an HTTP request—the same kind of request a browser makes when you click a link or submit a form, but typed as one line in a terminal.

- Think of it as **calling the hospital API server directly** instead of using the web screens.
- IT or integration engineers use it to **test** uploads, **automate** imports in scripts, or **repeat** the same action reliably.

You do **not** need curl for day-to-day clinical work; staff normally use the **web application**. curl is mainly for developers and administrators.

---

## Bulk patient import (CSV) vs the Imports page

**Bulk import** loads many patients from a spreadsheet export (EMR-style CSV).

1. **Format** — The file must be comma-separated with a **header row** matching the EMR columns our parser expects (same shape as `testdata/emr_patients_sample.csv`). A ready-made example with realistic Indian names is at **`examples/unifiedcare-patient-import-sample.csv`**.
2. **Important columns** — Each row needs at least **PatientName** and **RegistrationNo** (medical record number). Duplicate registration numbers at the same hospital are skipped.
3. **Upload API** — Staff with permissions send the file to:

   `POST /v1/hospitals/{hospital_id}/patients/import-csv`

   as **multipart form-data** with the file field named **`file`**, plus header **`X-Tenant-Slug: demo`** (or your tenant), and a valid **JWT** unless auth is disabled for local development.

4. **Imports page in the web app** (`/app/imports`) — Today this screen is mainly for **looking up the status** of an import batch by ID (for example after IT runs an upload). It is not a drag-and-drop upload wizard; uploading is usually done via API tooling or scripts.

### Example curl (for IT only)

Replace `BASE`, `TOKEN`, and `HOSPITAL_ID` with real values from your environment:

```bash
curl -sS -X POST "${BASE}/v1/hospitals/${HOSPITAL_ID}/patients/import-csv" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "X-Tenant-Slug: demo" \
  -F "file=@examples/unifiedcare-patient-import-sample.csv"
```

For a smoke test of many routes (advanced), see **`scripts/curl-all-routes.sh`** in the repo root.

---

## Summary

| Audience | Use |
|----------|-----|
| Doctors / nurses / billing | **Web app** — workspace bar, clinical, billing, OPD, etc. |
| Registration / bulk legacy data | **CSV import** via API (or future UI); sample file in **`examples/`** |
| Developers / DevOps | **curl** or **`scripts/curl-all-routes.sh`** to verify the API |
