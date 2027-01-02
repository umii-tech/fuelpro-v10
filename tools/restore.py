#!/usr/bin/env python3
"""Turn a Pump-Nigran backup JSON into SQL for a NEW, EMPTY database.
Usage: python3 restore.py backup.json > restore.sql
       psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f restore.sql
It never deletes or overwrites: it stops if any station already exists."""
import json, sys, uuid

ORDER = "stations units parties items nozzles shifts pending sales sale_lines purchases expenses ledger bank_accounts cash_moves advance_settlements handover_resolutions money payroll movements rate_history late_udhaar staff_receivables audit attendance dips meter_resets staff_loans".split()
SERIAL = "orgs stations units parties items nozzles ledger payroll audit movements rate_history expenses bank_accounts cash_moves advance_settlements handover_resolutions money late_udhaar staff_receivables dips meter_resets staff_loans".split()

d = json.load(open(sys.argv[1], encoding="utf-8"))
missing = [t for t in ORDER if t not in d]
if missing:
    print("WARNING: backup has no " + ", ".join(missing), file=sys.stderr)
print("BEGIN;\nDO $$ BEGIN IF EXISTS(SELECT 1 FROM stations) THEN RAISE EXCEPTION 'database is not empty'; END IF; END $$;")
for org in sorted({s["org_id"] for s in d["stations"]}):
    print(f"INSERT INTO orgs(id,name) VALUES({int(org)},'Restored business') ON CONFLICT DO NOTHING;")
for t in ORDER:
    rows = d.get(t) or []
    if t == "parties":  # PIN and lock data are never in a backup
        rows = [{**r, "fails": 0} for r in rows]
    if not rows:
        continue
    tag = "$r" + uuid.uuid4().hex + "$"
    # Triggers are off so restoring history does not post stock or money twice.
    # The type is schema-qualified: bare "money" would be the built-in currency type.
    print(f"ALTER TABLE {t} DISABLE TRIGGER USER;")
    print(f"INSERT INTO {t} SELECT * FROM jsonb_populate_recordset(NULL::public.{t},{tag}{json.dumps(rows)}{tag});")
    print(f"ALTER TABLE {t} ENABLE TRIGGER USER;")
for t in SERIAL:
    print(f"SELECT setval(pg_get_serial_sequence('{t}','id'),coalesce(max(id),0)+1,false) FROM {t};")
print("COMMIT;")
