-- Run after 024, before deploying v47.9. Back up first. Additive and safe to run twice.
BEGIN;
-- Structured audit details. Rows that carry them can never be changed or removed.
ALTER TABLE audit ADD COLUMN IF NOT EXISTS data jsonb;
CREATE OR REPLACE FUNCTION keep_decision_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 IF OLD.data IS NOT NULL THEN RAISE EXCEPTION 'decision audit is append-only'; END IF;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF; RETURN NEW; END $$;
DROP TRIGGER IF EXISTS audit_decision_keep ON audit;
CREATE TRIGGER audit_decision_keep BEFORE UPDATE OR DELETE ON audit FOR EACH ROW EXECUTE FUNCTION keep_decision_audit();

ALTER TABLE late_udhaar ADD COLUMN IF NOT EXISTS decision_note text;

-- A cash short the owner moved to a salesman, and what happened to it since. Append-only.
-- ref is the client_id of the 'assign' row: it stays the same after a backup restore.
CREATE TABLE IF NOT EXISTS staff_receivables(
 id bigserial PRIMARY KEY, unit_id int NOT NULL REFERENCES units, client_id text NOT NULL CHECK(length(client_id)>=8),
 shift_id text NOT NULL, staff_id int NOT NULL,
 kind text NOT NULL CHECK(kind IN('explanation','explanation_rejected','assign','recovery','reversal')),
 amount bigint NOT NULL CHECK(amount>=0), ref text, account text CHECK(account IN('cash','safe')),
 note text NOT NULL CHECK(length(note)>=3), actor text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(unit_id,client_id), FOREIGN KEY(unit_id,staff_id) REFERENCES parties(unit_id,id),
 CHECK((kind IN('explanation','explanation_rejected'))=(amount=0)),
 CHECK((kind IN('recovery','reversal'))=(ref IS NOT NULL)),
 CHECK((kind='recovery')=(account IS NOT NULL) OR kind='reversal'));
CREATE INDEX IF NOT EXISTS staff_receivables_shift ON staff_receivables(unit_id,shift_id);
CREATE OR REPLACE FUNCTION keep_receivable() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 RAISE EXCEPTION 'receivable entries are append-only'; END $$;
DROP TRIGGER IF EXISTS receivables_keep ON staff_receivables;
CREATE TRIGGER receivables_keep BEFORE UPDATE OR DELETE ON staff_receivables FOR EACH ROW EXECUTE FUNCTION keep_receivable();
COMMIT;
