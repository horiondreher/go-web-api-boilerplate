-- name: CreateDeliveryArea :one
INSERT INTO "delivery_area" (
    "merchant_id",
    "branch_id",
    "name",
  "city",
  "polygon_points"
)
VALUES (
    $1,
    $2,
    $3,
  $4,
  $5
)
RETURNING "id", "merchant_id", "branch_id", "name", "city", "polygon_points", "created_at", "modified_at";

-- name: ListDeliveryAreasByMerchant :many
SELECT "id", "merchant_id", "branch_id", "name", "city", "polygon_points", "created_at", "modified_at"
FROM "delivery_area"
WHERE "merchant_id" = $1
  AND "deleted_at" IS NULL
ORDER BY "city" ASC, "name" ASC;
