-- name: CreateBranch :one
INSERT INTO "branch" (
    "merchant_id",
    "name",
    "code",
    "address",
    "latitude",
  "longitude"
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
  $6
)
RETURNING "id", "merchant_id", "name", "code", "address", "latitude", "longitude", "created_at", "modified_at";

-- name: ListBranchesByMerchant :many
SELECT "id", "merchant_id", "name", "code", "address", "latitude", "longitude", "created_at", "modified_at"
FROM "branch"
WHERE "merchant_id" = $1
  AND "deleted_at" IS NULL
ORDER BY "created_at" ASC;

-- name: GetBranchByMerchantAndID :one
SELECT "id", "merchant_id", "name", "code", "address", "latitude", "longitude", "created_at", "modified_at"
FROM "branch"
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
LIMIT 1;
