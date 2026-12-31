-- Safe to run on the v3 database; keeps all data.
ALTER TABLE shifts ADD COLUMN IF NOT EXISTS reversed_at timestamptz, ADD COLUMN IF NOT EXISTS reversed_by text;
ALTER TABLE ledger ADD COLUMN IF NOT EXISTS shift_ref text;
CREATE INDEX IF NOT EXISTS shifts_unit_time ON shifts(unit_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ledger_party ON ledger(party_id);
CREATE INDEX IF NOT EXISTS payroll_staff ON payroll(staff_id, created_at);
