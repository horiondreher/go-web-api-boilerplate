BEGIN;

ALTER TABLE "product"
    RENAME COLUMN "price" TO "base_price";

ALTER TABLE "product"
    DROP COLUMN IF EXISTS "vat_percent";

ALTER TABLE "product"
    DROP CONSTRAINT IF EXISTS "chk_product_price";

ALTER TABLE "product"
    DROP CONSTRAINT IF EXISTS "chk_product_vat_percent";

ALTER TABLE "product"
    ADD CONSTRAINT "chk_product_base_price" CHECK ("base_price" >= 0);

COMMIT;
