# TDD Process Instructions

Follow strict TDD process:
1) Write failing test(s) first.
2) Implement minimum code to pass.
3) Refactor with tests green.
4) Keep scope minimal to this document.
5) Work in the order defined below.

---

## Project Context

- Architecture: Hexagonal
- API base: `/api/v1`
- Tenancy: shared DB, strict merchant isolation
- Auth: JWT bearer token
- Cross-merchant policy: `401 Unauthorized`
- Subscription gate policy: `402 Payment Required`

---

## Core Rules

- All business tables include `merchant_id`.
- Merchant is resolved from request host/subdomain.
- Merchant domain/subdomain is globally unique.
- Same user email may exist in multiple merchants.
- Never trust merchant from request body if token exists.
- Soft-delete means `deleted_at IS NOT NULL`.
- Soft-delete scope (v1): `merchant`, `subscription`, `product`.
- Cart and order ownership is session-based: frontend sends `session_id` (UUID).
- Cart/order flow must not require creating a user account.
- Active cart uniqueness is `(merchant_id, session_id)` where `is_active = true`.

---

## Domain Targets (v1)

- Merchant (`bakery`, `pharmacy`, `restaurant`)
- Branch
- Subscription
- Product
- Discount
- Product Add-on
- Cart
- Cart Item
- Inventory
- Order
- Order Item
- Payment Method

---

## Complete Domain Invariants (Schema-Aligned)

### Merchant
- Unique: `slug`, `domain`.
- Required: `name`, `slug`, `domain`, `type`.
- `type` enum: `bakery|pharmacy|restaurant`.

### Branch
- Belongs to merchant (`ON DELETE CASCADE`).
- Unique per merchant among active rows: `(merchant_id, code)` when `deleted_at IS NULL`.
- Latitude range: `-90..90`, longitude range: `-180..180`.

### User
- Belongs to merchant (`ON DELETE RESTRICT`).
- Optional branch (`ON DELETE SET NULL`).
- Unique globally: `uid`.
- Unique per merchant: `(merchant_id, email)`.
- Role enum: `owner|admin|employee`.

### Session (Auth Refresh Session)
- Belongs to merchant.
- Links to user via composite key `(merchant_id, user_email)`.
- Unique `uid` per auth session row.

### Subscription
- Belongs to merchant (`ON DELETE CASCADE`).
- Validity: `starts_at < ends_at`.
- Only one open subscription per merchant (`trial|active`, non-deleted).

### Product
- Belongs to merchant (`ON DELETE CASCADE`).
- Price `>= 0`, VAT `%` in `0..100`.
- Unique active SKU per merchant.

### Discount
- Belongs to merchant and product.
- Value in `1..100`.
- Validity: `starts_at < ends_at`.
- Unique active code per merchant.

### Product Add-on
- Belongs to merchant and product.
- Price `>= 0`.

### Cart / Cart Item / Cart Item Add-on
- Cart belongs to merchant and uses frontend `session_id` (UUID).
- One active cart per `(merchant_id, session_id)`.
- Cart item quantity `> 0`, price `>= 0`, VAT `%` in `0..100`.
- Add-on quantity `> 0`.

### Inventory
- Belongs to merchant and product.
- Unique row per `(merchant_id, product_id)`.
- `in_stock >= 0`, `reserved >= 0`.

### Payment Method
- Belongs to merchant.
- One active default per merchant.
- Type enum: `cash|card`.

### Order / Order Item
- Order belongs to merchant and uses frontend `session_id` (UUID).
- Optional `branch_id`, `cart_id`, `payment_method_id`.
- Totals are non-negative.
- Delivery requires full location (`address_line`, `city`, `lat`, `lng`).
- Order item quantity `> 0`, unit price `>= 0`, line total `>= 0`.

---

## Enums

### SubscriptionStatus
- `trial`
- `active`
- `past_due`
- `suspended`
- `canceled`

### OrderStatus
- `pending`
- `confirmed`
- `cancelled`
- `out_for_delivery`
- `completed`
- `refunded`

### Roles
- `owner`
- `admin`
- `employee`

### DiscountType (v1)
- `percentage`

---

## Permissions

- Owner:
  - manage employees
  - manage branches
  - manage subscription lifecycle
  - view sales/revenue reports
  - full business access

- Admin:
  - full business access
  - view sales/revenue reports
  - cannot cancel/delete subscription

- Employee:
  - product/cart/order/payment operations only
  - cannot manage employees/branches/subscription/reports

---

## Access Policies

### Cross-Merchant
- Accessing other merchant data returns `401`.

### Subscription Gate
- Allowed statuses for business operations: `trial`, `active`.
- Blocked statuses: `past_due`, `suspended`, `canceled`.
- Blocked response:
```json
{ "code": "subscription/inactive", "errors": "Subscription is not active" }
```

### Merchant Resolution
- Merchant is resolved by host/subdomain (example: `bakery-a.localhost`).
- Unknown host/subdomain returns `401`.
- Login authenticates in resolved merchant context only.

---

## Pricing Rules

- `price` in minor units (integer).
- `vat_percent` is percentage (integer or decimal).
- Discount type is percentage only in v1.
- Discount `value` range: `1..100`.
- Discount applies to base price only.
- VAT is computed after discount on discounted base price.

---

## Order Transition Rules

Allowed transitions:
- `pending -> confirmed`
- `confirmed -> out_for_delivery`
- `out_for_delivery -> completed`
- `pending -> cancelled`
- `confirmed -> cancelled`
- `confirmed|out_for_delivery|completed -> refunded` (only if paid)

Any other transition returns `422`.

---

## Vertical Rules

### Bakery
- add-ons allowed
- preorder/made-to-order allowed
- stock required unless made-to-order

### Pharmacy
- product has `requires_prescription`
- add-ons not allowed
- `prescription_ref` in cart item is optional and defaults `null`
- no oversell

### Restaurant
- add-ons allowed
- supports delivery/pickup flags
- cart item notes allowed

Restaurant flow coverage (inspired by live ordering UX):
- user must select order type first: `delivery` or `pickup`
- for delivery, location is mandatory
- support current-location flow (`lat`, `lng`) and manual address fallback
- changing location may change available branch/menu
- card payment is available in checkout alongside default cash
- primary city example for v1 tests: `Karachi`
- restaurant sample catalog style: Indo-Chinese mains, rice/noodles, sides, beverages

---

## API Contracts

Error format:
```json
{ "code": "string", "errors": "string|object|array" }
```

### POST /merchants
Request:
```json
{ "name": "Continental Bakery", "slug": "continental-bakery", "type": "bakery", "domain": "bakery-a.localhost" }
```
Success `201`:
```json
{ "id": "uuid", "name": "Continental Bakery", "slug": "continental-bakery", "type": "bakery", "domain": "bakery-a.localhost", "created_at": "2026-02-14T10:00:00Z" }
```
Failure: `422`, `409` duplicate slug/domain

### POST /branches
Request:
```json
{ "merchant_id": "uuid", "name": "Main Branch", "code": "BR001" }
```
Success `201`
Failure: `401`, `409`, `422`

### POST /subscriptions
Request:
```json
{ "merchant_id": "uuid", "plan": "starter", "status": "trial", "starts_at": "2026-02-14T00:00:00Z", "ends_at": "2026-03-14T00:00:00Z" }
```
Success `201`
Failure: `404` merchant not found, `422` invalid status, `409` active subscription conflict

### POST /login
Request:
```json
{ "email": "john@x.com", "password": "secret" }
```
Success `200` with token claims including:
- `merchant_id`
- `merchant_slug`
- `subscription_status`
Failure: `401` invalid credentials, `401` unknown host merchant

### POST /products
Request:
```json
{ "name": "Chocolate Cake", "sku": "CAKE-001", "price": 1299, "vat_percent": 15 }
```
Success `201`
Failure: `409` duplicate sku in merchant, `402` inactive subscription, `401` cross-merchant

### POST /products/{id}/discounts
Request:
```json
{ "code": "PAK001", "name": "Ramadan Offer", "type": "percentage", "value": 10, "starts_at": "2026-02-14T00:00:00Z", "ends_at": "2026-02-28T23:59:59Z" }
```
Success `201`
Failure: `422` invalid range/type, `409` duplicate code, `401` cross-merchant

### POST /products/{id}/addons
Request:
```json
{ "name": "Extra Cream", "price": 199 }
```
Success `201`
Failure: `422` pharmacy merchant, `401` cross-merchant

### POST /cart/items
Request:
```json
{ "session_id": "uuid", "product_id": "uuid", "quantity": 2, "addon_ids": ["uuid"], "prescription_ref": null, "note": "Less sugar" }
```
Success `200`
Failure: `409` out of stock, `402` inactive subscription, `401` cross-merchant

Guest checkout note:
- `session_id` is frontend-generated UUID.
- Cart creation/reuse is driven by `merchant_id + session_id`.
- No user creation/login is required for cart/order ownership.

### POST /orders
Request:
```json
{
  "cart_id": "uuid",
  "payment_method_id": "uuid",
  "fulfillment_type": "delivery",
  "location": {
    "address_line": "221B Main Street",
    "city": "Karachi",
    "lat": 24.8607,
    "lng": 67.0011
  }
}
```
Success `201` (status `pending`)
Failure: `422` empty cart, `422` missing location when `fulfillment_type=delivery`, `422` invalid order type, `401` cross-merchant, `402` inactive subscription

Additional restaurant checks:
- `pickup` order must not require location
- `delivery` order requires valid `lat/lng`
- location outside service area returns `422`

### POST /orders/{id}/pay
Request:
```json
{ "payment_method_id": "uuid", "amount": 2797 }
```
Success `200` (status `paid`)
Failure: `422` invalid transition, `401` wrong merchant payment method, `402` inactive subscription

### POST /payment-methods
Request:
```json
{ "type": "card", "label": "Visa **** 4242", "is_default": false }
```
Success `201`
Failure: `422`, `401`

### GET /payment-methods
Success `200` includes default cash:
```json
[{ "id": "cash", "type": "cash", "label": "Cash", "is_default": true }]
```

---

## Test Plan (Strict Order)

1. Merchant + branch + subscription creation linkage
2. Login token claims with host-based merchant resolution
3. Subscription gate allow/block behavior
4. Cross-merchant `401` behavior
5. Product CRUD (merchant scope)
6. Discount rules
7. Add-on rules
8. Cart/cart-item rules
9. Inventory reserve/deduct/insufficient stock
10. Order lifecycle + transition validation
11. Payment methods + pay order
12. Soft-delete visibility/blocking

---

## Failure Test Matrix (Must Include)

For every endpoint, include failure tests for:
- invalid payload (`422`)
- unauthorized (`401`)
- cross-merchant (`401`)
- subscription-inactive (`402`) where business endpoint
- duplicate conflict (`409`) where unique constraints exist
- missing resource (`404`) where applicable

---

## Test Definition Template

### Requirement: <name>
- Merchant Type: bakery|pharmacy|restaurant|all
- Given:
- When:
- Then:
- Expected HTTP code:
- Expected DB state:

### Minimum scenarios
- happy path
- validation failure
- authorization failure
- cross-merchant failure
- subscription gate failure
- soft-delete behavior

---

## Folder Rules

- Migrations: `db/postgres/migration`
- Queries: `db/postgres/query`
- SQLC generated: `internal/adapters/pgsqlc`
- Integration tests: `internal/adapters/http/v1`

---

## Done Criteria

- All scoped tests green.
- No cross-merchant leak.
- Subscription gate enforced.
- Soft-delete enforced for merchant/subscription/product.
- OpenAPI updated and `make openapi-check` passes.
