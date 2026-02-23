-- name: CreateProduct :one
INSERT INTO "product" (
    "merchant_id",
    "name",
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
    $9
)
RETURNING "id", "merchant_id", "name", "sku", "base_price", "is_preorder", "made_to_order", "requires_prescription", "available_for_delivery", "available_for_pickup", "created_at", "modified_at";

-- name: GetProductByMerchantAndID :one
SELECT "id", "merchant_id", "name", "sku", "base_price", "is_preorder", "made_to_order", "requires_prescription", "available_for_delivery", "available_for_pickup", "created_at", "modified_at"
FROM "product"
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
LIMIT 1;
