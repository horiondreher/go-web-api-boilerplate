DROP INDEX IF EXISTS "ix_product_merchant_category_active";

ALTER TABLE "product"
    DROP COLUMN IF EXISTS "category";
