-- name: GetMerchantByDomain :one
SELECT "id", "name", "slug", "logo", "number", "address", "ntn", "domain", "type", "created_at", "modified_at"
FROM "merchant"
WHERE "domain" = $1
	AND "deleted_at" IS NULL
LIMIT 1;

-- name: CreateMerchant :one
INSERT INTO "merchant" (
	"name",
	"slug",
	"logo",
	"number",
	"address",
	"ntn",
	"domain",
	"type"
)
VALUES (
	$1,
	$2,
	$3,
	$4
	,$5
	,$6
	,$7
	,$8
)
RETURNING "id", "name", "slug", "logo", "number", "address", "ntn", "domain", "type", "created_at", "modified_at";

-- name: GetMerchantBySlug :one
SELECT "id", "name", "slug", "logo", "number", "address", "ntn", "domain", "type", "created_at", "modified_at"
FROM "merchant"
WHERE "slug" = $1
	AND "deleted_at" IS NULL
LIMIT 1;

-- name: GetMerchantByID :one
SELECT "id", "name", "slug", "logo", "number", "address", "ntn", "domain", "type", "created_at", "modified_at"
FROM "merchant"
WHERE "id" = $1
	AND "deleted_at" IS NULL
LIMIT 1;

-- name: GetLatestSubscriptionByMerchant :one
SELECT "id", "merchant_id", "plan", "status", "starts_at", "ends_at", "created_at", "modified_at"
FROM "subscription"
WHERE "merchant_id" = $1
	AND "deleted_at" IS NULL
ORDER BY "created_at" DESC
LIMIT 1;
