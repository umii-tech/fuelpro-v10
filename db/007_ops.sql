-- Run once after 006.
BEGIN;
ALTER TABLE items ADD COLUMN capacity bigint CHECK(capacity>0);
ALTER TABLE shifts ADD COLUMN shift_type text NOT NULL DEFAULT 'day' CHECK(shift_type IN('day','night'));
CREATE TABLE dips(id bigserial PRIMARY KEY, unit_id int NOT NULL, item_id int NOT NULL, measured bigint NOT NULL CHECK(measured>=0), book bigint NOT NULL, actor text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), FOREIGN KEY(unit_id,item_id) REFERENCES items(unit_id,id));
CREATE TABLE meter_resets(id bigserial PRIMARY KEY, unit_id int NOT NULL REFERENCES units, nozzle_id int NOT NULL REFERENCES nozzles, old_reading bigint NOT NULL, new_reading bigint NOT NULL, reason text NOT NULL, actor text NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE attendance(unit_id int NOT NULL, staff_id int NOT NULL, day date NOT NULL, status text NOT NULL CHECK(status IN('present','absent','late')), PRIMARY KEY(staff_id,day), FOREIGN KEY(unit_id,staff_id) REFERENCES parties(unit_id,id));
-- Only deliveries are capped; reversals may still return stock.
CREATE FUNCTION cap_tank() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN IF NEW.sold=OLD.sold AND NEW.stock>OLD.stock AND NEW.stock>NEW.capacity THEN RAISE EXCEPTION 'tank capacity exceeded'; END IF; RETURN NEW; END $$;
CREATE TRIGGER tank_cap BEFORE UPDATE ON items FOR EACH ROW EXECUTE FUNCTION cap_tank();
COMMIT;
