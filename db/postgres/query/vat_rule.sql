-- name: CreateVATRule :one
INSERT INTO "vat_rule" (
    "merchant_id",
    "product_id",
    "payment_method_type",
    "vat_percent"
)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING "id", "merchant_id", "product_id", "payment_method_type", "vat_percent", "created_at", "modified_at";

-- name: GetVATRuleByMerchantProductAndPayment :one
SELECT "id", "merchant_id", "product_id", "payment_method_type", "vat_percent", "created_at", "modified_at"
FROM "vat_rule"
WHERE "merchant_id" = $1
  AND "product_id" = $2
  AND "payment_method_type" = $3
  AND "deleted_at" IS NULL
LIMIT 1;

-- name: GetDefaultVATRuleByMerchantAndPayment :one
SELECT "id", "merchant_id", "product_id", "payment_method_type", "vat_percent", "created_at", "modified_at"
FROM "vat_rule"
WHERE "merchant_id" = $1
  AND "product_id" IS NULL
  AND "payment_method_type" = $2
  AND "deleted_at" IS NULL
LIMIT 1;
