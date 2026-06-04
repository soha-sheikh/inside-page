#!/usr/bin/env python3
"""Stream EMR-shaped patient rows (header compatible with internal/emrpatient) to stdout or a file.

Usage:
  gen_emr_patients_csv.py --count N --reg-prefix PREFIX [--output PATH]

Registration numbers are PREFIX + zero-padded index so they stay unique per hospital when PREFIX includes hospital id.
"""
from __future__ import annotations

import argparse
import csv
import sys

HEADER = [
    "RegistrationType",
    "RegistrationNo",
    "EncodedDate",
    "PatientName",
    "MobileNo",
    "DateofBirth",
    "AgeDays",
    "AgeMonth",
    "AgeYear",
    "Gender",
    "CompanyName",
    "CompanyType",
    "DoctorName",
    "DepartmentName",
    "Specialisation",
    "Address",
    "AreaName",
    "IdentityTypeID",
    "IdentityNumber",
    "CityName",
    "StateName",
    "CountryName",
    "Localpin",
    "EnteredBy",
    "ShowAllDetails",
    "EDD",
    "LMP",
    "ReferralTypeName",
    "RefByName",
]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--count", type=int, required=True)
    ap.add_argument("--reg-prefix", required=True, help="e.g. STR7-HOSPSHORT- (digits appended)")
    ap.add_argument("--start-index", type=int, default=0)
    ap.add_argument("--output", default="-", help="- for stdout")
    args = ap.parse_args()

    out = sys.stdout if args.output == "-" else open(args.output, "w", newline="", encoding="utf-8")
    try:
        w = csv.writer(out)
        w.writerow(HEADER)
        pfx = args.reg_prefix.strip()
        for i in range(args.count):
            idx = args.start_index + i
            reg = f"{pfx}{idx:010d}"
            if len(reg) > 32:
                reg = reg[-32:]
            phone = f"9{idx % 1000000000:09d}"
            name = f"Stress Patient {idx}"
            w.writerow(
                [
                    "New Registration",
                    reg,
                    "01/01/2026",
                    name,
                    phone,
                    "01/01/1990",
                    "0",
                    "0",
                    "35",
                    "Male",
                    "SELF",
                    "SELF PAID",
                    "",
                    "",
                    "",
                    "Stress Addr",
                    "",
                    "Adhar Card",
                    f"ID{idx:012d}",
                    "BANGALORE",
                    "KARNATAKA",
                    "INDIA",
                    "560001",
                    "stress",
                    "1",
                    "",
                    "",
                    "Self",
                    "",
                ]
            )
    finally:
        if out is not sys.stdout:
            out.close()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
