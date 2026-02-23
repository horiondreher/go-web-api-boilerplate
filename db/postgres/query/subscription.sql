-- name: CreateSubscription :one
INSERT INTO "subscription" (
    "merchant_id",
    "plan",
    "status",
    "starts_at",
    "ends_at"
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING "id", "merchant_id", "plan", "status", "starts_at", "ends_at", "created_at", "modified_at";
