-- name: EnsureProductCategory :one
INSERT INTO "category" (
  "merchant_id",
  "name"
)
VALUES (
  $1,
  $2
)
ON CONFLICT ("merchant_id", "name") WHERE "deleted_at" IS NULL
DO UPDATE SET
  "modified_at" = CURRENT_TIMESTAMP
RETURNING "id", "name";

-- name: CreateProduct :one
WITH created AS (
  INSERT INTO "product" (
    "merchant_id",
    "name",
    "category_id",
    "sku",
    "base_price",
    "is_preorder",
    "made_to_order",
    "requires_prescription",
    "available_for_delivery",
    "available_for_pickup"
  )
  VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10
  )
  RETURNING "id", "merchant_id", "name", "category_id", "sku", "base_price", "is_preorder", "made_to_order", "requires_prescription", "available_for_delivery", "available_for_pickup", "created_at", "modified_at"
)
SELECT created."id", created."merchant_id", created."name", c."name" AS "category", created."sku", created."base_price", created."is_preorder", created."made_to_order", created."requires_prescription", created."available_for_delivery", created."available_for_pickup", created."created_at", created."modified_at"
FROM created
INNER JOIN "category" c ON c."id" = created."category_id" AND c."deleted_at" IS NULL;

-- name: GetProductByMerchantAndID :one
SELECT p."id", p."merchant_id", p."name", c."name" AS "category", p."sku", p."base_price", p."is_preorder", p."made_to_order", p."requires_prescription", p."available_for_delivery", p."available_for_pickup", p."created_at", p."modified_at"
FROM "product" p
INNER JOIN "category" c ON c."id" = p."category_id" AND c."deleted_at" IS NULL
WHERE p."merchant_id" = $1
  AND p."id" = $2
  AND p."deleted_at" IS NULL
LIMIT 1;

-- name: ListProductsByMerchant :many
SELECT p."id", p."merchant_id", p."name", c."name" AS "category", p."sku", p."base_price", p."is_preorder", p."made_to_order", p."requires_prescription", p."available_for_delivery", p."available_for_pickup", p."created_at", p."modified_at"
FROM "product" p
INNER JOIN "category" c ON c."id" = p."category_id" AND c."deleted_at" IS NULL
WHERE p."merchant_id" = $1
  AND p."deleted_at" IS NULL
ORDER BY p."name" ASC;

-- name: ListProductsByMerchantAndCategory :many
SELECT p."id", p."merchant_id", p."name", c."name" AS "category", p."sku", p."base_price", p."is_preorder", p."made_to_order", p."requires_prescription", p."available_for_delivery", p."available_for_pickup", p."created_at", p."modified_at"
FROM "product" p
INNER JOIN "category" c ON c."id" = p."category_id" AND c."deleted_at" IS NULL
WHERE p."merchant_id" = $1
  AND lower(c."name") = lower($2)
  AND p."deleted_at" IS NULL
ORDER BY p."name" ASC;
