-- Run once after 018, before deploying v45. Uses the function from 016. Old sales stay "general".
BEGIN;
ALTER TABLE sales ADD COLUMN IF NOT EXISTS sub_id int;
DROP TRIGGER IF EXISTS sales_named ON sales;
CREATE TRIGGER sales_named BEFORE INSERT ON sales FOR EACH ROW EXECUTE FUNCTION use_named_account();
COMMIT;
