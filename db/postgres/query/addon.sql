-- name: CreateProductAddon :one
INSERT INTO "product_addon" (
    "merchant_id",
    "product_id",
    "name",
    "price"
)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING "id", "merchant_id", "product_id", "name", "price", "created_at", "modified_at";
