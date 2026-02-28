BEGIN;

DROP TABLE IF EXISTS "session_area";
DROP TABLE IF EXISTS "branch_service_zone";
DROP TABLE IF EXISTS "zone_area";
DROP TABLE IF EXISTS "order_item";
DROP TABLE IF EXISTS "order";
DROP TABLE IF EXISTS "vat_rule";
DROP TABLE IF EXISTS "payment_method";
DROP TABLE IF EXISTS "inventory";
DROP TABLE IF EXISTS "cart_item";
DROP TABLE IF EXISTS "cart";
DROP TABLE IF EXISTS "product_addon";
DROP TABLE IF EXISTS "discount";
DROP TABLE IF EXISTS "product";
DROP TABLE IF EXISTS "subscription";
DROP TABLE IF EXISTS "session";
DROP TABLE IF EXISTS "user";
DROP TABLE IF EXISTS "area";
DROP TABLE IF EXISTS "zones";
DROP TABLE IF EXISTS "delivery_area";
DROP TABLE IF EXISTS "branch";
DROP TABLE IF EXISTS "merchant";

DROP TYPE IF EXISTS payment_method_type;
DROP TYPE IF EXISTS discount_type;
DROP TYPE IF EXISTS fulfillment_type;
DROP TYPE IF EXISTS order_status;
DROP TYPE IF EXISTS user_role;
DROP TYPE IF EXISTS subscription_status;
DROP TYPE IF EXISTS merchant_type;

COMMIT;