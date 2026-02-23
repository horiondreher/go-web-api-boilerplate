-- name: EnsureDefaultCashPaymentMethod :exec
INSERT INTO "payment_method" (
    "merchant_id",
    "type",
    "label",
    "is_default"
)
VALUES (
    $1,
    'cash',
    'Cash',
    TRUE
)
ON CONFLICT DO NOTHING;

-- name: GetDefaultCashPaymentMethodByMerchant :one
SELECT "id", "merchant_id", "type", "label", "is_default", "created_at", "modified_at"
FROM "payment_method"
WHERE "merchant_id" = $1
  AND "type" = 'cash'
  AND "deleted_at" IS NULL
ORDER BY "is_default" DESC, "created_at" ASC
LIMIT 1;

-- name: CreatePaymentMethod :one
INSERT INTO "payment_method" (
    "merchant_id",
    "type",
    "label",
    "is_default"
)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING "id", "merchant_id", "type", "label", "is_default", "created_at", "modified_at";

-- name: ListPaymentMethodsByMerchant :many
SELECT "id", "merchant_id", "type", "label", "is_default", "created_at", "modified_at"
FROM "payment_method"
WHERE "merchant_id" = $1
  AND "deleted_at" IS NULL
ORDER BY "is_default" DESC, "created_at" ASC;

-- name: GetPaymentMethodByMerchantAndID :one
SELECT "id", "merchant_id", "type", "label", "is_default", "created_at", "modified_at"
FROM "payment_method"
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
LIMIT 1;
