-- name: CreateDiscount :one
INSERT INTO "discount" (
    "merchant_id",
    "product_id",
    "code",
    "name",
    "type",
    "value",
    "starts_at",
    "ends_at"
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
RETURNING "id", "merchant_id", "product_id", "code", "name", "type", "value", "starts_at", "ends_at", "created_at", "modified_at";
