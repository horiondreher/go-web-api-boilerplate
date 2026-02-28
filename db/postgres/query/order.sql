-- name: GetCartByMerchantAndID :one
SELECT "id", "merchant_id", "session_id", "is_active", "created_at", "modified_at"
FROM "cart"
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "is_active" = TRUE
LIMIT 1;

-- name: CountCartItemsByMerchantAndCart :one
SELECT COUNT(*)::INT
FROM "cart_item"
WHERE "merchant_id" = $1
  AND "cart_id" = $2
  AND "deleted_at" IS NULL;

-- name: ListCartItemsByMerchantAndCart :many
SELECT "id", "merchant_id", "cart_id", "product_id", "quantity", "unit_price", "vat_percent", "note", "prescription_ref", "created_at", "modified_at"
FROM "cart_item"
WHERE "merchant_id" = $1
  AND "cart_id" = $2
  AND "deleted_at" IS NULL
ORDER BY "created_at" ASC;

-- name: CreateOrder :one
INSERT INTO "order" (
    "merchant_id",
  "session_id",
    "branch_id",
    "cart_id",
    "status",
    "fulfillment_type",
    "delivery_address_line",
    "delivery_city",
    "delivery_lat",
    "delivery_lng",
    "subtotal",
    "tax",
    "total"
)
VALUES (
    sqlc.arg(merchant_id),
    sqlc.arg(session_id),
  NULLIF(sqlc.arg(branch_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid),
    sqlc.arg(cart_id),
    sqlc.arg(status),
    sqlc.arg(fulfillment_type),
    sqlc.arg(delivery_address_line),
    sqlc.arg(delivery_city),
    sqlc.arg(delivery_lat),
    sqlc.arg(delivery_lng),
    sqlc.arg(subtotal),
    sqlc.arg(tax),
    sqlc.arg(total)
)
RETURNING "id", "merchant_id", "session_id", "branch_id", "cart_id", "status", "fulfillment_type", "subtotal", "tax", "total", "created_at", "modified_at";

-- name: CreateOrderItem :one
INSERT INTO "order_item" (
    "merchant_id",
    "order_id",
    "product_id",
    "quantity",
    "unit_price",
    "vat_percent",
    "line_total",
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
    $8,
    $9
)
RETURNING "id", "merchant_id", "order_id", "product_id", "quantity", "unit_price", "vat_percent", "line_total", "note", "prescription_ref", "created_at";

-- name: SetCartInactive :exec
UPDATE "cart"
SET "is_active" = FALSE,
    "modified_at" = CURRENT_TIMESTAMP
WHERE "merchant_id" = $1
  AND "id" = $2;

-- name: GetOrderByMerchantAndID :one
SELECT "id", "merchant_id", "session_id", "cart_id", "status", "fulfillment_type", "subtotal", "tax", "total", ("paid_at" IS NOT NULL)::bool AS "is_paid", "created_at", "modified_at"
FROM "order"
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
LIMIT 1;

-- name: UpdateOrderStatusByMerchant :one
UPDATE "order"
SET "status" = $3,
    "cancelled_at" = CASE WHEN $4::BOOL THEN CURRENT_TIMESTAMP ELSE "cancelled_at" END,
    "refunded_at" = CASE WHEN $5::BOOL THEN CURRENT_TIMESTAMP ELSE "refunded_at" END,
    "modified_at" = CURRENT_TIMESTAMP
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
RETURNING "id", "merchant_id", "session_id", "cart_id", "status", "fulfillment_type", "subtotal", "tax", "total", ("paid_at" IS NOT NULL)::bool AS "is_paid", "created_at", "modified_at";

-- name: MarkOrderPaidByMerchant :one
UPDATE "order"
SET "payment_method_id" = $3,
    "paid_at" = CURRENT_TIMESTAMP,
    "modified_at" = CURRENT_TIMESTAMP
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
  AND "paid_at" IS NULL
RETURNING "id", "merchant_id", "session_id", "cart_id", "status", "fulfillment_type", "subtotal", "tax", "total", TRUE AS "is_paid", "created_at", "modified_at";
