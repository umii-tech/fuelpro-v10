-- Run once, before deploying v36. Additive; keeps all data.
ALTER TABLE parties ADD COLUMN IF NOT EXISTS email text NOT NULL DEFAULT '';
