-- name: CreateVATRule :one
INSERT INTO "vat_rule" (
    "merchant_id",
    "product_id",
    "payment_method_type",
    "vat_percent"
)
VALUES (
  sqlc.arg(merchant_id),
  NULLIF(sqlc.arg(product_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid),
  sqlc.arg(payment_method_type),
  sqlc.arg(vat_percent)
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
