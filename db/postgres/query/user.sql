-- name: CreateUser :one
INSERT INTO "user" (
	"merchant_id"
	, "role"
	, "email"
	, "password"
	, "full_name"
	, "is_active"
	, "last_login"
	)
VALUES (
	$1
	, $2
	, $3
	, $4
	, $5
	, $6
	, $7
	) RETURNING "uid"
	, "merchant_id"
	, "email"
	, "full_name"
	, "created_at"
	, "modified_at";

-- name: GetUserByMerchantAndEmail :one
SELECT
	"id",
	"merchant_id",
	"role",
	"uid",
	"email",
	"password",
	"full_name",
	"is_active",
	COALESCE("last_login", CURRENT_TIMESTAMP) AS "last_login",
	"created_at",
	"modified_at"
FROM "user"
WHERE "merchant_id" = $1
	AND "email" = $2
	AND "deleted_at" IS NULL
LIMIT 1;

-- name: GetUserByMerchantAndUID :one
SELECT
	"id",
	"merchant_id",
	"role",
	"uid",
	"email",
	"password",
	"full_name",
	"is_active",
	COALESCE("last_login", CURRENT_TIMESTAMP) AS "last_login",
	"created_at",
	"modified_at"
FROM "user"
WHERE "merchant_id" = $1
	AND "uid" = $2
	AND "deleted_at" IS NULL
LIMIT 1;
