BEGIN;

ALTER TABLE "product"
    RENAME COLUMN "base_price" TO "price";

ALTER TABLE "product"
    ADD COLUMN IF NOT EXISTS "vat_percent" NUMERIC(5,2) NOT NULL DEFAULT 0;

ALTER TABLE "product"
    DROP CONSTRAINT IF EXISTS "chk_product_base_price";

ALTER TABLE "product"
    DROP CONSTRAINT IF EXISTS "chk_product_price";

ALTER TABLE "product"
    ADD CONSTRAINT "chk_product_price" CHECK ("price" >= 0);

ALTER TABLE "product"
    DROP CONSTRAINT IF EXISTS "chk_product_vat_percent";

ALTER TABLE "product"
    ADD CONSTRAINT "chk_product_vat_percent" CHECK ("vat_percent" >= 0 AND "vat_percent" <= 100);

COMMIT;
