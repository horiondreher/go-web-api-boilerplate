-- name: GetActiveCartByMerchantAndSession :one
SELECT "id", "merchant_id", "session_id", "is_active", "created_at", "modified_at"
FROM "cart"
WHERE "merchant_id" = $1
    AND "session_id" = $2
  AND "is_active" = TRUE
LIMIT 1;

-- name: CreateCart :one
INSERT INTO "cart" (
    "merchant_id",
    "session_id",
    "is_active"
)
VALUES (
    $1,
    $2,
    TRUE
)
RETURNING "id", "merchant_id", "session_id", "is_active", "created_at", "modified_at";

-- name: CreateCartItem :one
INSERT INTO "cart_item" (
    "merchant_id",
    "cart_id",
    "product_id",
    "quantity",
    "unit_price",
    "vat_percent",
    "note",
    "prescription_ref"
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
RETURNING "id", "merchant_id", "cart_id", "product_id", "quantity", "unit_price", "vat_percent", "note", "prescription_ref", "created_at", "modified_at";
