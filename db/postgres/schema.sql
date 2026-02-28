CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- =====================================================
-- ENUM TYPES
-- =====================================================

CREATE TYPE merchant_type AS ENUM ('bakery', 'pharmacy', 'restaurant');
CREATE TYPE subscription_status AS ENUM ('trial', 'active', 'past_due', 'suspended', 'canceled');
CREATE TYPE user_role AS ENUM ('owner', 'admin', 'employee');
CREATE TYPE order_status AS ENUM ('pending', 'confirmed', 'cancelled', 'out_for_delivery', 'completed', 'refunded');
CREATE TYPE fulfillment_type AS ENUM ('pickup', 'delivery');
CREATE TYPE discount_type AS ENUM ('percentage');
CREATE TYPE payment_method_type AS ENUM ('cash', 'card');

-- =====================================================
-- TABLES
-- =====================================================

CREATE TABLE "merchant" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(255) NOT NULL,
    "slug" VARCHAR(255) NOT NULL,
    "domain" VARCHAR(255) NOT NULL,
    "type" merchant_type NOT NULL,
    "logo" VARCHAR(1024) NOT NULL DEFAULT '',
    "number" VARCHAR(64) NOT NULL DEFAULT '',
    "address" VARCHAR(1024) NOT NULL DEFAULT '',
    "ntn" VARCHAR(64) NOT NULL DEFAULT '',
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "uq_merchant_slug" UNIQUE ("slug"),
    CONSTRAINT "uq_merchant_domain" UNIQUE ("domain")
);

CREATE TABLE "branch" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "code" VARCHAR(64) NOT NULL,
    "address" VARCHAR(1024) NOT NULL,
    "latitude" DOUBLE PRECISION NOT NULL,
    "longitude" DOUBLE PRECISION NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_branch_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "chk_branch_latitude" CHECK ("latitude" >= -90 AND "latitude" <= 90),
    CONSTRAINT "chk_branch_longitude" CHECK ("longitude" >= -180 AND "longitude" <= 180)
);

CREATE TABLE "delivery_area" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "branch_id" UUID NOT NULL,
    "name" VARCHAR(150) NOT NULL,
    "city" VARCHAR(100) NOT NULL,
    "polygon_points" JSONB NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_delivery_area_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_delivery_area_branch" FOREIGN KEY ("branch_id") REFERENCES "branch" ("id") ON DELETE CASCADE
);

CREATE TABLE "zones" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "name" VARCHAR(150) NOT NULL,
    "city" VARCHAR(100) NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_zones_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE
);

CREATE TABLE "area" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "name" VARCHAR(150) NOT NULL,
    "city" VARCHAR(100) NOT NULL,
    "polygon_points" JSONB NOT NULL DEFAULT '[]'::jsonb,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ
);

CREATE TABLE "zone_area" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "zone_id" UUID NOT NULL,
    "area_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_zone_area_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_zone_area_zone" FOREIGN KEY ("zone_id") REFERENCES "zones" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_zone_area_area" FOREIGN KEY ("area_id") REFERENCES "area" ("id") ON DELETE CASCADE
);

CREATE TABLE "branch_service_zone" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "branch_id" UUID NOT NULL,
    "zone_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_branch_service_zone_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_branch_service_zone_branch" FOREIGN KEY ("branch_id") REFERENCES "branch" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_branch_service_zone_zone" FOREIGN KEY ("zone_id") REFERENCES "zones" ("id") ON DELETE CASCADE
);

CREATE TABLE "session_area" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "session_id" UUID NOT NULL,
    "area_id" UUID NOT NULL,
    "resolution_source" VARCHAR(20) NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_session_area_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_session_area_area" FOREIGN KEY ("area_id") REFERENCES "area" ("id") ON DELETE CASCADE,
    CONSTRAINT "chk_session_area_source" CHECK ("resolution_source" IN ('manual', 'coordinates'))
);

CREATE TABLE "user" (
    "id" BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "uid" UUID NOT NULL DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "email" VARCHAR(255) NOT NULL,
    "password" VARCHAR(255) NOT NULL,
    "full_name" VARCHAR(255) NOT NULL,
    "role" user_role NOT NULL DEFAULT 'employee',
    "branch_id" UUID,
    "is_active" BOOLEAN NOT NULL,
    "last_login" TIMESTAMPTZ,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "uq_user_uid" UNIQUE ("uid"),
    CONSTRAINT "uq_user_merchant_email" UNIQUE ("merchant_id", "email"),
    CONSTRAINT "fk_user_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE RESTRICT,
    CONSTRAINT "fk_user_branch" FOREIGN KEY ("branch_id") REFERENCES "branch" ("id") ON DELETE SET NULL
);

CREATE TABLE "session" (
    "id" BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "uid" UUID NOT NULL,
    "merchant_id" UUID NOT NULL,
    "user_email" VARCHAR(255) NOT NULL,
    "refresh_token" VARCHAR NOT NULL,
    "user_agent" VARCHAR(255) NOT NULL,
    "client_ip" VARCHAR(255) NOT NULL,
    "is_blocked" BOOLEAN NOT NULL DEFAULT FALSE,
    "expires_at" TIMESTAMPTZ NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "uq_session_uid" UNIQUE ("uid"),
    CONSTRAINT "fk_session_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE RESTRICT,
    CONSTRAINT "fk_session_user_merchant_email"
        FOREIGN KEY ("merchant_id", "user_email")
        REFERENCES "user" ("merchant_id", "email") ON DELETE CASCADE
);

CREATE TABLE "subscription" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "plan" VARCHAR(100) NOT NULL,
    "status" subscription_status NOT NULL,
    "starts_at" TIMESTAMPTZ NOT NULL,
    "ends_at" TIMESTAMPTZ NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_subscription_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "chk_subscription_dates" CHECK ("starts_at" < "ends_at")
);

CREATE TABLE "category" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "name" VARCHAR(100) NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_category_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE
);

CREATE TABLE "product" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "category_id" UUID NOT NULL,
    "sku" VARCHAR(100) NOT NULL,
    "base_price" BIGINT NOT NULL,
    "is_preorder" BOOLEAN NOT NULL DEFAULT FALSE,
    "made_to_order" BOOLEAN NOT NULL DEFAULT FALSE,
    "requires_prescription" BOOLEAN NOT NULL DEFAULT FALSE,
    "available_for_delivery" BOOLEAN NOT NULL DEFAULT TRUE,
    "available_for_pickup" BOOLEAN NOT NULL DEFAULT TRUE,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_product_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_product_category" FOREIGN KEY ("category_id") REFERENCES "category" ("id") ON DELETE RESTRICT,
    CONSTRAINT "chk_product_base_price" CHECK ("base_price" >= 0)
);

CREATE TABLE "discount" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "product_id" UUID NOT NULL,
    "code" VARCHAR(50) NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "type" discount_type NOT NULL,
    "value" NUMERIC(5,2) NOT NULL,
    "starts_at" TIMESTAMPTZ NOT NULL,
    "ends_at" TIMESTAMPTZ NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_discount_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_discount_product" FOREIGN KEY ("product_id") REFERENCES "product" ("id") ON DELETE CASCADE,
    CONSTRAINT "chk_discount_value" CHECK ("value" >= 1 AND "value" <= 100),
    CONSTRAINT "chk_discount_dates" CHECK ("starts_at" < "ends_at")
);

CREATE TABLE "product_addon" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "product_id" UUID NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "price" BIGINT NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_addon_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_addon_product" FOREIGN KEY ("product_id") REFERENCES "product" ("id") ON DELETE CASCADE,
    CONSTRAINT "chk_addon_price" CHECK ("price" >= 0)
);

CREATE TABLE "cart" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "session_id" UUID NOT NULL,
    "is_active" BOOLEAN NOT NULL DEFAULT TRUE,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "fk_cart_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE
);

CREATE TABLE "cart_item" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "cart_id" UUID NOT NULL,
    "product_id" UUID NOT NULL,
    "quantity" INTEGER NOT NULL,
    "unit_price" BIGINT NOT NULL,
    "vat_percent" NUMERIC(5,2) NOT NULL,
    "note" VARCHAR(500),
    "prescription_ref" VARCHAR(255),
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_cart_item_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_cart_item_cart" FOREIGN KEY ("cart_id") REFERENCES "cart" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_cart_item_product" FOREIGN KEY ("product_id") REFERENCES "product" ("id") ON DELETE RESTRICT,
    CONSTRAINT "chk_cart_item_quantity" CHECK ("quantity" > 0),
    CONSTRAINT "chk_cart_item_unit_price" CHECK ("unit_price" >= 0),
    CONSTRAINT "chk_cart_item_vat_percent" CHECK ("vat_percent" >= 0 AND "vat_percent" <= 100)
);

CREATE TABLE "inventory" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "product_id" UUID NOT NULL,
    "in_stock" INTEGER NOT NULL DEFAULT 0,
    "reserved" INTEGER NOT NULL DEFAULT 0,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "fk_inventory_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_inventory_product" FOREIGN KEY ("product_id") REFERENCES "product" ("id") ON DELETE CASCADE,
    CONSTRAINT "chk_inventory_in_stock" CHECK ("in_stock" >= 0),
    CONSTRAINT "chk_inventory_reserved" CHECK ("reserved" >= 0)
);

CREATE TABLE "payment_method" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "type" payment_method_type NOT NULL,
    "label" VARCHAR(255) NOT NULL,
    "is_default" BOOLEAN NOT NULL DEFAULT FALSE,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_payment_method_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE
);

CREATE TABLE "vat_rule" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "product_id" UUID,
    "payment_method_type" payment_method_type NOT NULL,
    "vat_percent" NUMERIC(5,2) NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_vat_rule_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_vat_rule_product" FOREIGN KEY ("product_id") REFERENCES "product" ("id") ON DELETE CASCADE,
    CONSTRAINT "chk_vat_rule_percent" CHECK ("vat_percent" >= 0 AND "vat_percent" <= 100)
);

CREATE TABLE "order" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "session_id" UUID NOT NULL,
    "branch_id" UUID,
    "cart_id" UUID,
    "status" order_status NOT NULL DEFAULT 'pending',
    "fulfillment_type" fulfillment_type NOT NULL DEFAULT 'pickup',
    "delivery_address_line" VARCHAR(255),
    "delivery_city" VARCHAR(100),
    "delivery_lat" NUMERIC(10,7),
    "delivery_lng" NUMERIC(10,7),
    "subtotal" BIGINT NOT NULL,
    "tax" BIGINT NOT NULL,
    "total" BIGINT NOT NULL,
    "payment_method_id" UUID,
    "paid_at" TIMESTAMPTZ,
    "cancelled_at" TIMESTAMPTZ,
    "refunded_at" TIMESTAMPTZ,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "modified_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMPTZ,
    CONSTRAINT "fk_order_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_order_branch" FOREIGN KEY ("branch_id") REFERENCES "branch" ("id") ON DELETE SET NULL,
    CONSTRAINT "fk_order_cart" FOREIGN KEY ("cart_id") REFERENCES "cart" ("id") ON DELETE SET NULL,
    CONSTRAINT "fk_order_payment_method" FOREIGN KEY ("payment_method_id") REFERENCES "payment_method" ("id") ON DELETE SET NULL,
    CONSTRAINT "chk_order_delivery_location"
        CHECK (
            ("fulfillment_type" = 'pickup')
            OR (
                "fulfillment_type" = 'delivery'
                AND "delivery_address_line" IS NOT NULL
                AND "delivery_city" IS NOT NULL
                AND "delivery_lat" IS NOT NULL
                AND "delivery_lng" IS NOT NULL
            )
        ),
    CONSTRAINT "chk_order_subtotal" CHECK ("subtotal" >= 0),
    CONSTRAINT "chk_order_tax" CHECK ("tax" >= 0),
    CONSTRAINT "chk_order_total" CHECK ("total" >= 0)
);

CREATE TABLE "order_item" (
    "id" UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    "merchant_id" UUID NOT NULL,
    "order_id" UUID NOT NULL,
    "product_id" UUID NOT NULL,
    "quantity" INTEGER NOT NULL,
    "unit_price" BIGINT NOT NULL,
    "vat_percent" NUMERIC(5,2) NOT NULL,
    "line_total" BIGINT NOT NULL,
    "note" VARCHAR(500),
    "prescription_ref" VARCHAR(255),
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "fk_order_item_merchant" FOREIGN KEY ("merchant_id") REFERENCES "merchant" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_order_item_order" FOREIGN KEY ("order_id") REFERENCES "order" ("id") ON DELETE CASCADE,
    CONSTRAINT "fk_order_item_product" FOREIGN KEY ("product_id") REFERENCES "product" ("id") ON DELETE RESTRICT,
    CONSTRAINT "chk_order_item_quantity" CHECK ("quantity" > 0),
    CONSTRAINT "chk_order_item_unit_price" CHECK ("unit_price" >= 0),
    CONSTRAINT "chk_order_item_line_total" CHECK ("line_total" >= 0)
);

-- =====================================================
-- INDEXES
-- =====================================================

CREATE UNIQUE INDEX "ux_branch_merchant_code_active" ON "branch" ("merchant_id", "code") WHERE "deleted_at" IS NULL;
CREATE UNIQUE INDEX "ux_delivery_area_branch_name_active" ON "delivery_area" ("branch_id", "name") WHERE "deleted_at" IS NULL;
CREATE INDEX "ix_delivery_area_merchant_id" ON "delivery_area" ("merchant_id");
CREATE UNIQUE INDEX "ux_area_city_name_active" ON "area" ("city", "name") WHERE "deleted_at" IS NULL;
CREATE INDEX "ix_area_city" ON "area" ("city");
CREATE UNIQUE INDEX "ux_zones_merchant_city_name_active" ON "zones" ("merchant_id", "city", "name") WHERE "deleted_at" IS NULL;
CREATE INDEX "ix_zones_merchant_id" ON "zones" ("merchant_id");
CREATE UNIQUE INDEX "ux_zone_area_active" ON "zone_area" ("zone_id", "area_id") WHERE "deleted_at" IS NULL;
CREATE INDEX "ix_zone_area_merchant_id" ON "zone_area" ("merchant_id");
CREATE INDEX "ix_zone_area_zone_id" ON "zone_area" ("zone_id");
CREATE INDEX "ix_zone_area_area_id" ON "zone_area" ("area_id");
CREATE UNIQUE INDEX "ux_branch_service_zone_active" ON "branch_service_zone" ("branch_id", "zone_id") WHERE "deleted_at" IS NULL;
CREATE INDEX "ix_branch_service_zone_merchant_id" ON "branch_service_zone" ("merchant_id");
CREATE INDEX "ix_branch_service_zone_branch_id" ON "branch_service_zone" ("branch_id");
CREATE INDEX "ix_branch_service_zone_zone_id" ON "branch_service_zone" ("zone_id");
CREATE UNIQUE INDEX "ux_session_area_merchant_session_active" ON "session_area" ("merchant_id", "session_id") WHERE "deleted_at" IS NULL;
CREATE INDEX "ix_session_area_area_id" ON "session_area" ("area_id");
CREATE INDEX "ix_user_merchant_id" ON "user" ("merchant_id");
CREATE INDEX "ix_session_merchant_id" ON "session" ("merchant_id");
CREATE UNIQUE INDEX "ux_subscription_one_open_per_merchant"
    ON "subscription" ("merchant_id")
    WHERE "deleted_at" IS NULL AND "status" IN ('trial', 'active');
CREATE UNIQUE INDEX "ux_category_merchant_name_active" ON "category" ("merchant_id", "name") WHERE "deleted_at" IS NULL;
CREATE UNIQUE INDEX "ux_product_merchant_sku_active" ON "product" ("merchant_id", "sku") WHERE "deleted_at" IS NULL;
CREATE INDEX "ix_product_category_id" ON "product" ("category_id");
CREATE INDEX "ix_product_merchant_category_active" ON "product" ("merchant_id", "category_id") WHERE "deleted_at" IS NULL;
CREATE UNIQUE INDEX "ux_discount_merchant_code_active" ON "discount" ("merchant_id", "code") WHERE "deleted_at" IS NULL;
CREATE UNIQUE INDEX "ux_cart_merchant_session_active" ON "cart" ("merchant_id", "session_id") WHERE "is_active" = TRUE;
CREATE UNIQUE INDEX "ux_inventory_merchant_product" ON "inventory" ("merchant_id", "product_id");
CREATE UNIQUE INDEX "ux_vat_rule_merchant_payment_default_active"
    ON "vat_rule" ("merchant_id", "payment_method_type")
    WHERE "product_id" IS NULL AND "deleted_at" IS NULL;
CREATE UNIQUE INDEX "ux_vat_rule_merchant_product_payment_active"
    ON "vat_rule" ("merchant_id", "product_id", "payment_method_type")
    WHERE "product_id" IS NOT NULL AND "deleted_at" IS NULL;
CREATE UNIQUE INDEX "ux_payment_method_default_per_merchant_active"
    ON "payment_method" ("merchant_id")
    WHERE "is_default" = TRUE AND "deleted_at" IS NULL;
CREATE INDEX "ix_order_merchant_status" ON "order" ("merchant_id", "status");
CREATE INDEX "ix_order_item_order_id" ON "order_item" ("order_id");