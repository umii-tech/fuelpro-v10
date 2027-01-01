-- Run once after 012, with a fresh backup taken first. Additive; keeps all data.
BEGIN;
-- P0-02: a salary payment remembers any loan installment cut from it, and can be reversed exactly once.
ALTER TABLE payroll ADD COLUMN IF NOT EXISTS loan bigint NOT NULL DEFAULT 0 CHECK(loan>=0);
ALTER TABLE payroll ADD COLUMN IF NOT EXISTS reversed_at timestamptz, ADD COLUMN IF NOT EXISTS reversed_by text;
-- Reversing a salary payment that carried an installment puts the installment back on the loan balance.
ALTER TABLE staff_loans DROP CONSTRAINT IF EXISTS staff_loans_kind_check;
ALTER TABLE staff_loans ADD CONSTRAINT staff_loans_kind_check CHECK(kind IN('loan','repayment','undo_repayment'));
COMMIT;
