-- Run once after 021, before deploying. Back up first.
BEGIN;
CREATE TABLE IF NOT EXISTS rate_changes(id bigserial PRIMARY KEY, unit_id int NOT NULL, item_id int NOT NULL, old_price bigint, new_price bigint NOT NULL CHECK(new_price>0),
 effective_at timestamptz NOT NULL, changed_at timestamptz, status text NOT NULL DEFAULT 'scheduled' CHECK(status IN('scheduled','read','approved','cancelled')),
 read_by text, late_reason text NOT NULL DEFAULT '', approved_by text, approved_at timestamptz, FOREIGN KEY(unit_id,item_id) REFERENCES items(unit_id,id));
CREATE UNIQUE INDEX IF NOT EXISTS rate_change_open ON rate_changes(item_id) WHERE status IN('scheduled','read');
CREATE TABLE IF NOT EXISTS rate_readings(change_id bigint NOT NULL REFERENCES rate_changes, nozzle_id int NOT NULL REFERENCES nozzles, reading bigint NOT NULL, shift_id text, PRIMARY KEY(change_id,nozzle_id));
CREATE TABLE IF NOT EXISTS rate_audit(id bigserial PRIMARY KEY, unit_id int NOT NULL, change_id bigint NOT NULL, actor text NOT NULL, detail text NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE OR REPLACE FUNCTION keep_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'rate audit is append-only'; END $$;
DROP TRIGGER IF EXISTS rate_audit_keep ON rate_audit;
CREATE TRIGGER rate_audit_keep BEFORE UPDATE OR DELETE OR TRUNCATE ON rate_audit FOR EACH STATEMENT EXECUTE FUNCTION keep_audit();
-- While a change is open, no other screen may move that price.
CREATE OR REPLACE FUNCTION guard_rate() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 IF NEW.price<>OLD.price AND coalesce(current_setting('app.ratechange',true),'')='' AND EXISTS(SELECT 1 FROM rate_changes c WHERE c.item_id=NEW.id AND (c.status IN('scheduled','read') OR (c.status='approved' AND EXISTS(SELECT 1 FROM rate_readings r WHERE r.change_id=c.id AND r.shift_id IS NULL))))
 THEN RAISE EXCEPTION 'rate change open: use the rate change card'; END IF; RETURN NEW; END $$;
DROP TRIGGER IF EXISTS rate_guard ON items;
CREATE TRIGGER rate_guard BEFORE UPDATE ON items FOR EACH ROW EXECUTE FUNCTION guard_rate();
CREATE OR REPLACE FUNCTION log_item() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE k text; q bigint := 0; p bigint := NEW.price; c bigint := NEW.cost; r text := coalesce(current_setting('app.ref',true),'');
BEGIN
  IF TG_OP='INSERT' THEN k := 'opening'; q := coalesce(NEW.stock,0);
  ELSE
    IF NEW.price<>OLD.price THEN
      INSERT INTO rate_history(unit_id,item_id,old_price,new_price,stock,cost,actor) VALUES(NEW.unit_id,NEW.id,OLD.price,NEW.price,OLD.stock,OLD.cost,coalesce(nullif(current_setting('app.actor',true),''),'system'));
    END IF;
    IF NEW.sold>OLD.sold THEN k := 'sale'; q := OLD.sold-NEW.sold; p := coalesce(nullif(current_setting('app.price',true),'')::bigint,NEW.price);
    ELSIF NEW.sold<OLD.sold THEN k := 'reversal'; q := OLD.sold-NEW.sold;
      SELECT price,cost INTO p,c FROM movements WHERE item_id=NEW.id AND ref=r AND kind='sale' ORDER BY (price=nullif(current_setting('app.price',true),'')::bigint) DESC NULLS LAST LIMIT 1;
      IF NOT FOUND THEN p := 0; c := 0; END IF;
    ELSIF NEW.stock IS DISTINCT FROM OLD.stock THEN k := 'purchase'; q := NEW.stock-OLD.stock;
    END IF;
  END IF;
  IF q<>0 THEN INSERT INTO movements(unit_id,item_id,kind,qty,balance,price,cost,ref) VALUES(NEW.unit_id,NEW.id,k,q,NEW.stock,p,c,r); END IF;
  RETURN NEW;
END $$;
COMMIT;
