BEGIN;

ALTER TABLE "branch"
DROP CONSTRAINT IF EXISTS "chk_branch_delivery_radius_km";

ALTER TABLE "branch"
DROP COLUMN IF EXISTS "delivery_radius_km";

COMMIT;
