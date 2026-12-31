-- Records who entered office recoveries and payments. Safe to repeat.
ALTER TABLE ledger ADD COLUMN IF NOT EXISTS actor text;
ALTER TABLE ledger ALTER COLUMN actor SET DEFAULT NULLIF(current_setting('app.actor', true), '');
