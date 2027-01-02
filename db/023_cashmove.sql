-- Phase 1: cash movement and shift handover. Additive, safe to run twice; no existing row changes.
BEGIN;
CREATE TABLE IF NOT EXISTS cash_moves(
 id bigserial PRIMARY KEY, unit_id int NOT NULL REFERENCES units, client_id text NOT NULL CHECK(length(client_id)>=8),
 type text NOT NULL CHECK(type IN('handover','owner_advance','purchase_advance','owner_drawing','bank_deposit')),
 amount bigint NOT NULL CHECK(amount>0), received_amount bigint CHECK(received_amount>=0 AND received_amount<=amount),
 from_staff int NOT NULL, to_staff int, recipient_name text NOT NULL DEFAULT '', bank_account_id int,
 from_shift text NOT NULL, to_shift text,
 status text NOT NULL DEFAULT 'pending' CHECK(status IN('pending','confirmed','disputed','settled','reversed')),
 purpose text NOT NULL DEFAULT '', reference text NOT NULL DEFAULT '',
 created_by text NOT NULL, approved_by text, approved_at timestamptz, confirmed_by text, confirmed_at timestamptz,
 reversed_by text, reversed_at timestamptz, reversal_reason text,
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(unit_id,client_id), UNIQUE(unit_id,id),
 FOREIGN KEY(unit_id,from_staff) REFERENCES parties(unit_id,id), FOREIGN KEY(unit_id,to_staff) REFERENCES parties(unit_id,id),
 FOREIGN KEY(unit_id,bank_account_id) REFERENCES bank_accounts(unit_id,id),
 CHECK(type<>'handover' OR (to_staff IS NOT NULL AND to_staff<>from_staff)),
 CHECK(type<>'purchase_advance' OR (to_staff IS NOT NULL AND length(purpose)>=3)),
 CHECK(type NOT IN('owner_advance','owner_drawing') OR (length(recipient_name)>=2 AND length(purpose)>=3)),
 CHECK(type<>'bank_deposit' OR bank_account_id IS NOT NULL),
 CHECK(status<>'reversed' OR (reversed_by IS NOT NULL AND length(coalesce(reversal_reason,''))>=3)));
CREATE INDEX IF NOT EXISTS cash_moves_open ON cash_moves(unit_id,status,type);
CREATE INDEX IF NOT EXISTS cash_moves_from ON cash_moves(unit_id,from_shift);
CREATE INDEX IF NOT EXISTS cash_moves_to ON cash_moves(unit_id,to_staff,status);

CREATE UNIQUE INDEX IF NOT EXISTS purchases_unit_id ON purchases(unit_id,id);
CREATE TABLE IF NOT EXISTS advance_settlements(
 id bigserial PRIMARY KEY, unit_id int NOT NULL, move_id bigint NOT NULL, client_id text NOT NULL CHECK(length(client_id)>=8),
 kind text NOT NULL CHECK(kind IN('purchase','cash_return')), purchase_id text, amount bigint NOT NULL CHECK(amount>0),
 actor text NOT NULL, note text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now(),
 reversed_at timestamptz, reversed_by text, reversal_reason text,
 UNIQUE(unit_id,client_id), FOREIGN KEY(unit_id,move_id) REFERENCES cash_moves(unit_id,id),
 FOREIGN KEY(unit_id,purchase_id) REFERENCES purchases(unit_id,id),
 CHECK((kind='purchase')=(purchase_id IS NOT NULL)),
 CHECK(reversed_at IS NULL OR (reversed_by IS NOT NULL AND length(coalesce(reversal_reason,''))>=3)));
CREATE INDEX IF NOT EXISTS advance_settlements_move ON advance_settlements(unit_id,move_id);

-- The part of a short handover that has since been explained. Nothing can be written off.
CREATE TABLE IF NOT EXISTS handover_resolutions(
 id bigserial PRIMARY KEY, unit_id int NOT NULL, move_id bigint NOT NULL, client_id text NOT NULL CHECK(length(client_id)>=8),
 outcome text NOT NULL CHECK(outcome IN('received_later','sender_liable','receiver_liable')),
 amount bigint NOT NULL CHECK(amount>0), responsible_staff int NOT NULL, reason text NOT NULL CHECK(length(reason)>=3),
 actor text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(unit_id,client_id), FOREIGN KEY(unit_id,move_id) REFERENCES cash_moves(unit_id,id),
 FOREIGN KEY(unit_id,responsible_staff) REFERENCES parties(unit_id,id));

-- The new money locations can only be used by a recorded movement, never by a manual transfer.
ALTER TABLE money ADD COLUMN IF NOT EXISTS move_id bigint;
ALTER TABLE money DROP CONSTRAINT IF EXISTS money_account_check;
ALTER TABLE money ADD CONSTRAINT money_account_check CHECK(account IN('cash','bank','digital','safe','transit','advance','drawing'));
ALTER TABLE money DROP CONSTRAINT IF EXISTS money_move_fk;
ALTER TABLE money ADD CONSTRAINT money_move_fk FOREIGN KEY(unit_id,move_id) REFERENCES cash_moves(unit_id,id);
ALTER TABLE money DROP CONSTRAINT IF EXISTS money_move_needed;
ALTER TABLE money ADD CONSTRAINT money_move_needed CHECK(account NOT IN('transit','advance','drawing') OR move_id IS NOT NULL);

CREATE OR REPLACE FUNCTION move_outstanding(m cash_moves) RETURNS bigint LANGUAGE sql STABLE AS $$
 SELECT CASE WHEN m.type='handover' THEN m.amount-coalesce(m.received_amount,0)-coalesce((SELECT sum(amount) FROM handover_resolutions WHERE move_id=m.id),0)::bigint
 ELSE m.amount-coalesce((SELECT sum(amount) FROM advance_settlements WHERE move_id=m.id AND reversed_at IS NULL),0)::bigint END $$;

CREATE OR REPLACE FUNCTION guard_move() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE advance boolean := NEW.type IN('owner_advance','purchase_advance'); s text;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'cash movements are never deleted'; END IF;
 -- A shift link must be a shift of the same business.
 FOREACH s IN ARRAY ARRAY[NEW.from_shift,NEW.to_shift] LOOP
  IF s IS NOT NULL AND NOT EXISTS(SELECT 1 FROM shifts WHERE unit_id=NEW.unit_id AND id=s UNION ALL SELECT 1 FROM pending WHERE unit_id=NEW.unit_id AND id=s) THEN
   RAISE EXCEPTION 'shift does not belong to this business'; END IF;
 END LOOP;
 IF TG_OP='INSERT' THEN
  IF NEW.status<>'pending' OR NEW.received_amount IS NOT NULL THEN RAISE EXCEPTION 'a movement starts as pending'; END IF;
  RETURN NEW;
 END IF;
 IF (NEW.unit_id,NEW.client_id,NEW.type,NEW.amount,NEW.from_staff,NEW.to_staff,NEW.bank_account_id,NEW.created_by,NEW.created_at,NEW.recipient_name,NEW.purpose)
    IS DISTINCT FROM (OLD.unit_id,OLD.client_id,OLD.type,OLD.amount,OLD.from_staff,OLD.to_staff,OLD.bank_account_id,OLD.created_by,OLD.created_at,OLD.recipient_name,OLD.purpose) THEN
  RAISE EXCEPTION 'posted movement details cannot be rewritten'; END IF;
 -- A rejected or returned shift may be replaced; the same movement follows the new one.
 IF NEW.from_shift<>OLD.from_shift AND NOT EXISTS(SELECT 1 FROM pending WHERE id=OLD.from_shift AND status IN('rejected','returned')) THEN
  RAISE EXCEPTION 'shift link cannot change'; END IF;
 IF OLD.to_shift IS NOT NULL AND NEW.to_shift IS DISTINCT FROM OLD.to_shift AND NOT EXISTS(SELECT 1 FROM pending WHERE id=OLD.to_shift AND status IN('rejected','returned')) THEN
  RAISE EXCEPTION 'shift link cannot change'; END IF;
 IF OLD.received_amount IS NOT NULL AND NEW.received_amount IS DISTINCT FROM OLD.received_amount THEN
  RAISE EXCEPTION 'the received amount is recorded once'; END IF;
 IF NEW.status=OLD.status THEN RETURN NEW; END IF;
 IF NOT (CASE
   WHEN NEW.status='reversed' THEN OLD.status<>'reversed' AND NOT EXISTS(SELECT 1 FROM advance_settlements WHERE move_id=OLD.id AND reversed_at IS NULL)
     AND NOT EXISTS(SELECT 1 FROM shifts WHERE id=OLD.to_shift AND reversed_at IS NULL)
   WHEN NEW.type='handover' AND OLD.status='pending' THEN (NEW.status='confirmed' AND NEW.received_amount=NEW.amount) OR (NEW.status='disputed' AND NEW.received_amount<NEW.amount)
   WHEN NEW.type='handover' AND OLD.status='disputed' THEN NEW.status='confirmed' AND move_outstanding(NEW)=0
   WHEN advance AND OLD.status='pending' THEN NEW.status='confirmed' AND NEW.approved_by IS NOT NULL
   WHEN advance AND OLD.status='confirmed' THEN NEW.status='settled' AND move_outstanding(NEW)=0
   WHEN advance AND OLD.status='settled' THEN NEW.status='confirmed' AND move_outstanding(NEW)>0
   ELSE OLD.status='pending' AND NEW.status='confirmed' END) THEN
  RAISE EXCEPTION 'status cannot change from % to %',OLD.status,NEW.status; END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS cash_moves_guard ON cash_moves;
CREATE TRIGGER cash_moves_guard BEFORE INSERT OR UPDATE OR DELETE ON cash_moves FOR EACH ROW EXECUTE FUNCTION guard_move();

CREATE OR REPLACE FUNCTION log_move() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='UPDATE' AND NEW.status=OLD.status THEN RETURN NEW; END IF;
 INSERT INTO audit(unit_id,staff_id,actor,detail) VALUES(NEW.unit_id,NEW.from_staff,coalesce(nullif(current_setting('app.actor',true),''),NEW.created_by),
   'Cash movement #'||NEW.id||' '||NEW.type||' '||NEW.status||' Rs '||round(NEW.amount/100.0,2));
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS cash_moves_log ON cash_moves;
CREATE TRIGGER cash_moves_log AFTER INSERT OR UPDATE ON cash_moves FOR EACH ROW EXECUTE FUNCTION log_move();

-- Locking the movement row makes two simultaneous settlements wait for each other.
CREATE OR REPLACE FUNCTION guard_settlement() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE m cash_moves; bill bigint;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'settlements are never deleted'; END IF;
 IF TG_OP='UPDATE' THEN
  IF OLD.reversed_at IS NOT NULL OR NEW.reversed_at IS NULL OR
     (NEW.unit_id,NEW.move_id,NEW.client_id,NEW.kind,NEW.purchase_id,NEW.amount,NEW.actor,NEW.note,NEW.created_at) IS DISTINCT FROM
     (OLD.unit_id,OLD.move_id,OLD.client_id,OLD.kind,OLD.purchase_id,OLD.amount,OLD.actor,OLD.note,OLD.created_at) THEN
   RAISE EXCEPTION 'a settlement can only be reversed, once'; END IF;
  RETURN NEW;
 END IF;
 SELECT * INTO m FROM cash_moves WHERE id=NEW.move_id AND unit_id=NEW.unit_id FOR UPDATE;
 IF NOT FOUND OR m.type NOT IN('owner_advance','purchase_advance') THEN RAISE EXCEPTION 'not an advance of this business'; END IF;
 IF m.status NOT IN('confirmed','settled') THEN RAISE EXCEPTION 'the advance is not approved'; END IF;
 IF NOT EXISTS(SELECT 1 FROM shifts WHERE id=m.from_shift AND reversed_at IS NULL) THEN RAISE EXCEPTION 'the shift that paid this advance is not posted'; END IF;
 IF NEW.amount>move_outstanding(m) THEN RAISE EXCEPTION 'settlement is more than the outstanding advance'; END IF;
 IF NEW.purchase_id IS NOT NULL THEN
  SELECT total INTO bill FROM purchases WHERE id=NEW.purchase_id AND unit_id=NEW.unit_id FOR UPDATE;
  IF NEW.amount+coalesce((SELECT sum(amount) FROM advance_settlements WHERE purchase_id=NEW.purchase_id AND reversed_at IS NULL),0)>bill THEN
   RAISE EXCEPTION 'settlement is more than the purchase bill'; END IF;
 END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS settlements_guard ON advance_settlements;
CREATE TRIGGER settlements_guard BEFORE INSERT OR UPDATE OR DELETE ON advance_settlements FOR EACH ROW EXECUTE FUNCTION guard_settlement();

CREATE OR REPLACE FUNCTION settle_status() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE cash_moves m SET status=CASE WHEN move_outstanding(m)=0 THEN 'settled' ELSE 'confirmed' END WHERE m.id=NEW.move_id;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS settlements_status ON advance_settlements;
CREATE TRIGGER settlements_status AFTER INSERT OR UPDATE ON advance_settlements FOR EACH ROW EXECUTE FUNCTION settle_status();

CREATE OR REPLACE FUNCTION guard_resolution() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE m cash_moves;
BEGIN
 IF TG_OP<>'INSERT' THEN RAISE EXCEPTION 'resolutions are permanent'; END IF;
 SELECT * INTO m FROM cash_moves WHERE id=NEW.move_id AND unit_id=NEW.unit_id FOR UPDATE;
 IF NOT FOUND OR m.type<>'handover' OR m.status<>'disputed' THEN RAISE EXCEPTION 'there is no open difference on this movement'; END IF;
 IF NEW.amount>move_outstanding(m) THEN RAISE EXCEPTION 'resolution is more than the difference'; END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS resolutions_guard ON handover_resolutions;
CREATE TRIGGER resolutions_guard BEFORE INSERT OR UPDATE OR DELETE ON handover_resolutions FOR EACH ROW EXECUTE FUNCTION guard_resolution();

CREATE OR REPLACE FUNCTION resolve_status() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE cash_moves m SET status='confirmed' WHERE m.id=NEW.move_id AND move_outstanding(m)=0;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS resolutions_status ON handover_resolutions;
CREATE TRIGGER resolutions_status AFTER INSERT ON handover_resolutions FOR EACH ROW EXECUTE FUNCTION resolve_status();
COMMIT;
