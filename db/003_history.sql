-- Run once after 002. Keeps all data.
BEGIN;
ALTER TABLE items ADD COLUMN cost bigint NOT NULL DEFAULT 0, ADD COLUMN last_rate bigint NOT NULL DEFAULT 0, ADD COLUMN sold bigint NOT NULL DEFAULT 0;
CREATE TABLE movements(id bigserial PRIMARY KEY, unit_id int NOT NULL, item_id int NOT NULL REFERENCES items, kind text NOT NULL, qty bigint NOT NULL, balance bigint, price bigint NOT NULL, cost bigint NOT NULL, ref text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE rate_history(id bigserial PRIMARY KEY, unit_id int NOT NULL, item_id int NOT NULL REFERENCES items, old_price bigint NOT NULL, new_price bigint NOT NULL, stock bigint, cost bigint NOT NULL, actor text NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE purchases(id text PRIMARY KEY, unit_id int NOT NULL, supplier_id int NOT NULL, item_id int NOT NULL, invoice text NOT NULL, qty bigint NOT NULL CHECK(qty>0), rate bigint NOT NULL CHECK(rate>0), old_rate bigint NOT NULL, sale_rate bigint NOT NULL, total bigint NOT NULL, carriage bigint NOT NULL CHECK(carriage>=0), tip bigint NOT NULL CHECK(tip>=0), created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY(unit_id,supplier_id) REFERENCES parties(unit_id,id), FOREIGN KEY(unit_id,item_id) REFERENCES items(unit_id,id));
CREATE TABLE expenses(id bigserial PRIMARY KEY, unit_id int NOT NULL REFERENCES units, category text NOT NULL, amount bigint NOT NULL, ref text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now());

CREATE FUNCTION log_item() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE k text; q bigint := 0; p bigint := NEW.price; c bigint := NEW.cost; r text := coalesce(current_setting('app.ref',true),'');
BEGIN
  IF TG_OP='INSERT' THEN k := 'opening'; q := coalesce(NEW.stock,0);
  ELSE
    IF NEW.price<>OLD.price THEN
      INSERT INTO rate_history(unit_id,item_id,old_price,new_price,stock,cost,actor) VALUES(NEW.unit_id,NEW.id,OLD.price,NEW.price,OLD.stock,OLD.cost,coalesce(nullif(current_setting('app.actor',true),''),'system'));
    END IF;
    IF NEW.sold>OLD.sold THEN k := 'sale'; q := OLD.sold-NEW.sold;
    ELSIF NEW.sold<OLD.sold THEN k := 'reversal'; q := OLD.sold-NEW.sold;
      SELECT price,cost INTO p,c FROM movements WHERE item_id=NEW.id AND ref=r AND kind='sale' LIMIT 1;
      IF NOT FOUND THEN p := 0; c := 0; END IF;
    ELSIF NEW.stock IS DISTINCT FROM OLD.stock THEN k := 'purchase'; q := NEW.stock-OLD.stock;
    END IF;
  END IF;
  IF q<>0 THEN INSERT INTO movements(unit_id,item_id,kind,qty,balance,price,cost,ref) VALUES(NEW.unit_id,NEW.id,k,q,NEW.stock,p,c,r); END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER item_log AFTER INSERT OR UPDATE ON items FOR EACH ROW EXECUTE FUNCTION log_item();

CREATE FUNCTION log_salary() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN INSERT INTO expenses(unit_id,category,amount) VALUES(NEW.unit_id,NEW.kind,NEW.amount); RETURN NEW; END $$;
CREATE TRIGGER payroll_expense AFTER INSERT ON payroll FOR EACH ROW EXECUTE FUNCTION log_salary();

-- Carry existing records into the histories.
INSERT INTO movements(unit_id,item_id,kind,qty,balance,price,cost) SELECT unit_id,id,'opening',stock,stock,price,0 FROM items WHERE stock>0;
INSERT INTO expenses(unit_id,category,amount,created_at) SELECT unit_id,kind,amount,created_at FROM payroll;
INSERT INTO expenses(unit_id,category,amount,ref,created_at) SELECT unit_id,'shift expense',(input->>'expense')::bigint,id,created_at FROM shifts WHERE reversed_at IS NULL AND (input->>'expense')::bigint>0;
COMMIT;
