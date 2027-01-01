-- Run once after 015, before deploying v40. Additive; old entries stay "general".
BEGIN;
ALTER TABLE payroll ADD COLUMN IF NOT EXISTS sub_id int;
-- app.sub is set by the server for one transaction: the named account chosen for a salary, loan or reversal.
CREATE OR REPLACE FUNCTION use_named_account() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE s int := nullif(current_setting('app.sub',true),'')::int;
BEGIN
  IF s IS NULL OR s=0 OR NEW.account NOT IN('bank','digital') THEN RETURN NEW; END IF;
  PERFORM 1 FROM bank_accounts WHERE id=s AND unit_id=NEW.unit_id AND type=NEW.account FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'account does not belong to this business'; END IF;
  IF TG_TABLE_NAME='money' THEN
    IF NEW.amount<0 AND (SELECT coalesce(sum(amount),0) FROM money WHERE sub_id=s)+NEW.amount<0 THEN RAISE EXCEPTION 'not enough balance in this account'; END IF;
  END IF;
  NEW.sub_id := s;
  RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS payroll_named ON payroll;
CREATE TRIGGER payroll_named BEFORE INSERT ON payroll FOR EACH ROW EXECUTE FUNCTION use_named_account();
DROP TRIGGER IF EXISTS money_named ON money;
CREATE TRIGGER money_named BEFORE INSERT ON money FOR EACH ROW EXECUTE FUNCTION use_named_account();
COMMIT;
