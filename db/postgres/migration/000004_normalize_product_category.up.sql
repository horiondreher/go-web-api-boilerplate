BEGIN;

CREATE TABLE IF NOT EXISTS "category" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "name" VARCHAR(100) NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_category_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS "ux_category_merchant_name_active"
    ON "category" ("merchant_id", "name")
    WHERE "deleted_at" IS NULL;

INSERT INTO "category" ("merchant_id", "name")
SELECT DISTINCT "merchant_id", trim("category")
FROM "product"
WHERE "deleted_at" IS NULL
  AND trim("category") <> ''
ON CONFLICT ("merchant_id", "name") WHERE "deleted_at" IS NULL DO NOTHING;

ALTER TABLE "product"
    ADD COLUMN IF NOT EXISTS "category_id" UUID;

UPDATE "product" p
SET "category_id" = c."id"
FROM "category" c
WHERE c."merchant_id" = p."merchant_id"
  AND c."name" = trim(p."category")
  AND c."deleted_at" IS NULL;

INSERT INTO "category" ("merchant_id", "name")
SELECT DISTINCT "merchant_id", 'general'
FROM "product"
WHERE "category_id" IS NULL
ON CONFLICT ("merchant_id", "name") WHERE "deleted_at" IS NULL DO NOTHING;

UPDATE "product" p
SET "category_id" = c."id"
FROM "category" c
WHERE p."category_id" IS NULL
    AND c."merchant_id" = p."merchant_id"
    AND c."name" = 'general'
    AND c."deleted_at" IS NULL;

ALTER TABLE "product"
    ALTER COLUMN "category_id" SET NOT NULL;

ALTER TABLE "product"
    ADD CONSTRAINT "fk_product_category" FOREIGN KEY ("category_id") REFERENCES "category" ("id") ON DELETE RESTRICT;

DROP INDEX IF EXISTS "ix_product_merchant_category_active";

CREATE INDEX IF NOT EXISTS "ix_product_category_id" ON "product" ("category_id");
CREATE INDEX IF NOT EXISTS "ix_product_merchant_category_active"
    ON "product" ("merchant_id", "category_id")
    WHERE "deleted_at" IS NULL;

ALTER TABLE "product"
    DROP COLUMN IF EXISTS "category";

COMMIT;
