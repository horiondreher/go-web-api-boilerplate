ALTER TABLE "product"
    ADD COLUMN IF NOT EXISTS "category" VARCHAR(100);

UPDATE "product"
SET "category" = 'general'
WHERE "category" IS NULL;

ALTER TABLE "product"
    ALTER COLUMN "category" SET NOT NULL;

CREATE INDEX IF NOT EXISTS "ix_product_merchant_category_active"
    ON "product" ("merchant_id", lower("category"))
    WHERE "deleted_at" IS NULL;
