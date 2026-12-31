-- Run once after 003. Additive; keeps all data.
BEGIN;
ALTER TABLE parties ADD COLUMN credit_limit bigint NOT NULL DEFAULT 0 CHECK(credit_limit>=0);
CREATE TABLE pending(id text PRIMARY KEY, unit_id int NOT NULL, staff_id int NOT NULL, input jsonb NOT NULL, status text NOT NULL DEFAULT 'pending', decided_by text, note text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now(), FOREIGN KEY(unit_id,staff_id) REFERENCES parties(unit_id,id));
CREATE TABLE money(id bigserial PRIMARY KEY, unit_id int NOT NULL REFERENCES units, account text NOT NULL CHECK(account IN('cash','bank','digital')), amount bigint NOT NULL, note text NOT NULL, ref text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE ops(id text PRIMARY KEY);
CREATE FUNCTION salary_cash() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN INSERT INTO money(unit_id,account,amount,note) VALUES(NEW.unit_id,'cash',-NEW.amount,NEW.kind); RETURN NEW; END $$;
CREATE TRIGGER payroll_cash AFTER INSERT ON payroll FOR EACH ROW EXECUTE FUNCTION salary_cash();
-- Past shortages and excesses now count in profit.
INSERT INTO expenses(unit_id,category,amount,ref,created_at) SELECT unit_id,'cash short/excess',expected-counted,id,created_at FROM shifts WHERE reversed_at IS NULL AND expected<>counted;
COMMIT;
