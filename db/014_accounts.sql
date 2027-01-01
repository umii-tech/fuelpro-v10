-- v34: named bank and digital accounts. Additive, safe to run twice. Old entries stay "general".
BEGIN;
CREATE TABLE IF NOT EXISTS bank_accounts(id serial PRIMARY KEY, unit_id int NOT NULL REFERENCES units, type text NOT NULL CHECK(type IN('bank','digital')), name text NOT NULL, active boolean NOT NULL DEFAULT true, UNIQUE(unit_id,type,name), UNIQUE(unit_id,id));
ALTER TABLE money ADD COLUMN IF NOT EXISTS sub_id int;
ALTER TABLE money DROP CONSTRAINT IF EXISTS money_sub_fk;
ALTER TABLE money ADD CONSTRAINT money_sub_fk FOREIGN KEY(unit_id,sub_id) REFERENCES bank_accounts(unit_id,id);
COMMIT;
