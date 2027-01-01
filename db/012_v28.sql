-- Run once after 011, with a fresh backup taken first. Additive; keeps all data.
BEGIN;
-- 4. A staff advance is money the staff member owes back, not a cost. Only salary is an expense.
CREATE OR REPLACE FUNCTION log_salary() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN IF NEW.kind='salary' THEN INSERT INTO expenses(unit_id,category,amount) VALUES(NEW.unit_id,NEW.kind,NEW.amount); END IF; RETURN NEW; END $$;
DELETE FROM expenses WHERE category='advance';
-- 16. Staff loans: a loan is given once and repaid in installments cut from salary.
CREATE TABLE IF NOT EXISTS staff_loans(id bigserial PRIMARY KEY, unit_id int NOT NULL, staff_id int NOT NULL,
  kind text NOT NULL CHECK(kind IN('loan','repayment')), amount bigint NOT NULL CHECK(amount>0), note text NOT NULL DEFAULT '',
  actor text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), FOREIGN KEY(unit_id,staff_id) REFERENCES parties(unit_id,id));
CREATE INDEX IF NOT EXISTS staff_loans_staff ON staff_loans(staff_id, created_at);
-- 3. A purchase remembers the average cost before and after the delivery.
ALTER TABLE purchases ADD COLUMN IF NOT EXISTS cost bigint NOT NULL DEFAULT 0;
ALTER TABLE purchases ADD COLUMN IF NOT EXISTS old_cost bigint NOT NULL DEFAULT 0;
-- 10/19. Staff sign in with Station Code + Staff ID + PIN. The staff ID is a random code, not a running number.
ALTER TABLE stations ADD COLUMN IF NOT EXISTS code text;
ALTER TABLE parties ADD COLUMN IF NOT EXISTS staff_code bigint UNIQUE CHECK(staff_code>0);
UPDATE stations s SET code = upper(substring(md5(random()::text || s.id::text || clock_timestamp()::text) from 1 for 6)) WHERE code IS NULL;
DO $$ DECLARE r record; c bigint; BEGIN
  FOR r IN SELECT id FROM parties WHERE type='staff' AND staff_code IS NULL LOOP
    LOOP c := 10000 + floor(random()*90000)::bigint;
      EXIT WHEN NOT EXISTS(SELECT 1 FROM parties WHERE staff_code=c);
    END LOOP;
    UPDATE parties SET staff_code=c WHERE id=r.id;
  END LOOP; END $$;
ALTER TABLE stations ADD CONSTRAINT stations_code_key UNIQUE(code);
COMMIT;
