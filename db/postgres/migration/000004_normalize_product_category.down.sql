BEGIN;

ALTER TABLE "product"
    ADD COLUMN IF NOT EXISTS "category" VARCHAR(100);

UPDATE "product" p
SET "category" = c."name"
FROM "category" c
WHERE c."id" = p."category_id";

UPDATE "product"
SET "category" = 'general'
WHERE "category" IS NULL;

ALTER TABLE "product"
    ALTER COLUMN "category" SET NOT NULL;

DROP INDEX IF EXISTS "ix_product_merchant_category_active";
DROP INDEX IF EXISTS "ix_product_category_id";

ALTER TABLE "product"
    DROP CONSTRAINT IF EXISTS "fk_product_category";

ALTER TABLE "product"
    DROP COLUMN IF EXISTS "category_id";

DROP INDEX IF EXISTS "ux_category_merchant_name_active";
DROP TABLE IF EXISTS "category";

CREATE INDEX IF NOT EXISTS "ix_product_merchant_category_active"
    ON "product" ("merchant_id", lower("category"))
    WHERE "deleted_at" IS NULL;

COMMIT;
