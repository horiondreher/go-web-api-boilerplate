-- name: CreateCategory :one
INSERT INTO "category" (
    "merchant_id",
    "name"
)
VALUES (
    $1,
    $2
)
RETURNING "id", "merchant_id", "name", "created_at", "modified_at";

-- name: ListCategoriesByMerchant :many
SELECT "id", "merchant_id", "name", "created_at", "modified_at"
FROM "category"
WHERE "merchant_id" = $1
  AND "deleted_at" IS NULL
ORDER BY "name" ASC;

-- name: UpdateCategoryByMerchantAndID :one
UPDATE "category"
SET "name" = $3,
    "modified_at" = CURRENT_TIMESTAMP
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
RETURNING "id", "merchant_id", "name", "created_at", "modified_at";

-- name: CountActiveProductsByMerchantAndCategory :one
SELECT COUNT(*)
FROM "product"
WHERE "merchant_id" = $1
  AND "category_id" = $2
  AND "deleted_at" IS NULL;

-- name: DeleteCategoryByMerchantAndID :exec
UPDATE "category"
SET "deleted_at" = CURRENT_TIMESTAMP,
    "modified_at" = CURRENT_TIMESTAMP
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL;
