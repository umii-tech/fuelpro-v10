-- Run once after 017, before deploying v44. Keeps the real expiry date while a business is suspended.
ALTER TABLE orgs ADD COLUMN IF NOT EXISTS saved_expiry timestamptz;
