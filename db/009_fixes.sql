-- Additive and safe to run more than once. Run after 008.
BEGIN;
ALTER TABLE shifts DROP CONSTRAINT IF EXISTS shifts_shift_type_check;
ALTER TABLE shifts ADD CONSTRAINT shifts_shift_type_check CHECK(shift_type IN('day','morning','evening','night'));
ALTER TABLE attendance DROP CONSTRAINT IF EXISTS attendance_status_check;
ALTER TABLE attendance ADD CONSTRAINT attendance_status_check CHECK(status IN('present','absent','late','leave','half_day'));
ALTER TABLE orgs ADD COLUMN IF NOT EXISTS platform_note text NOT NULL DEFAULT '';
COMMIT;
