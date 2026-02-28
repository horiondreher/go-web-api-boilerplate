-- name: CreateArea :one
INSERT INTO "area" (
    "name",
    "city",
    "polygon_points"
)
VALUES (
    $1,
    $2,
    $3
)
RETURNING "id", "name", "city", "polygon_points", "created_at", "modified_at";

-- name: GetAreaByID :one
SELECT "id", "name", "city", "polygon_points", "created_at", "modified_at"
FROM "area"
WHERE "id" = $1
  AND "deleted_at" IS NULL
LIMIT 1;

-- name: ListAreas :many
SELECT "id", "name", "city", "polygon_points", "created_at", "modified_at"
FROM "area"
WHERE "deleted_at" IS NULL
ORDER BY "city" ASC, "name" ASC;

-- name: ListAreasByCity :many
SELECT "id", "name", "city", "polygon_points", "created_at", "modified_at"
FROM "area"
WHERE lower("city") = lower($1)
  AND "deleted_at" IS NULL
ORDER BY "name" ASC;

-- name: CreateZone :one
INSERT INTO "zones" (
    "merchant_id",
    "name",
    "city"
)
VALUES (
    $1,
    $2,
    $3
)
RETURNING "id", "merchant_id", "name", "city", "created_at", "modified_at";

-- name: GetZoneByMerchantAndID :one
SELECT "id", "merchant_id", "name", "city", "created_at", "modified_at"
FROM "zones"
WHERE "merchant_id" = $1
  AND "id" = $2
  AND "deleted_at" IS NULL
LIMIT 1;

-- name: CreateZoneArea :exec
INSERT INTO "zone_area" (
    "merchant_id",
    "zone_id",
    "area_id"
)
VALUES (
    $1,
    $2,
    $3
)
ON CONFLICT DO NOTHING;

-- name: ListZoneAreasByMerchantAndZone :many
SELECT "id", "merchant_id", "zone_id", "area_id", "created_at", "modified_at"
FROM "zone_area"
WHERE "merchant_id" = $1
  AND "zone_id" = $2
  AND "deleted_at" IS NULL
ORDER BY "created_at" ASC;

-- name: CreateBranchServiceZone :exec
INSERT INTO "branch_service_zone" (
    "merchant_id",
    "branch_id",
    "zone_id"
)
VALUES (
    $1,
    $2,
    $3
)
ON CONFLICT DO NOTHING;

-- name: UpsertSessionArea :exec
INSERT INTO "session_area" (
    "merchant_id",
    "session_id",
    "area_id",
    "resolution_source"
)
VALUES (
    $1,
    $2,
    $3,
    $4
)
ON CONFLICT ("merchant_id", "session_id") WHERE "deleted_at" IS NULL
DO UPDATE SET
    "area_id" = EXCLUDED."area_id",
    "resolution_source" = EXCLUDED."resolution_source",
    "modified_at" = CURRENT_TIMESTAMP;

-- name: GetSessionAreaByMerchantAndSession :one
SELECT "id", "merchant_id", "session_id", "area_id", "resolution_source", "created_at", "modified_at"
FROM "session_area"
WHERE "merchant_id" = $1
  AND "session_id" = $2
  AND "deleted_at" IS NULL
LIMIT 1;

-- name: IsAreaDeliverableForMerchant :one
SELECT EXISTS (
    SELECT 1
    FROM "branch_service_zone" bsz
    INNER JOIN "zone_area" za
      ON za."merchant_id" = bsz."merchant_id"
     AND za."zone_id" = bsz."zone_id"
     AND za."deleted_at" IS NULL
    WHERE bsz."merchant_id" = $1
      AND za."area_id" = $2
      AND bsz."deleted_at" IS NULL
) AS "deliverable";
