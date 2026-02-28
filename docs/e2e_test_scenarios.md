# E2E Business Rules Test Checklist

Base API path: `/api/v1`

## Scope

Covers end-to-end business rules for:
- Admin setup
- Auth lifecycle
- Owner protected operations
- Guest checkout
- Order lifecycle and payment
- Catalog extensions (discounts/add-ons)
- Delivery area and VAT administration
- Tenant isolation and subscription gating

---

## Scenario 1: Admin setup happy path

**Given** a platform operator with access to admin endpoints

**When** the operator:
1. Creates merchant via `POST /admin/merchants`
2. Creates branch via `POST /admin/branches`
3. Creates active subscription via `POST /admin/subscriptions`

**Then**:
- Merchant is created (201)
- Branch is created (201)
- Subscription is created (201)
- Merchant host can be resolved for later owner/guest requests

---

## Scenario 2: Owner auth + catalog setup

**Given** an active merchant and owner user credentials

**When** owner:
1. Logs in via `POST /login` using merchant host
2. Creates product via `POST /owner/products` **with required `category`**
3. Sets inventory via `PUT /owner/inventory/{id}`
4. Creates payment method via `POST /owner/payment-methods`
5. Lists products via `GET /owner/products` and `GET /owner/products?category={category}`
6. Lists payment methods via `GET /owner/payment-methods`

**Then**:
- Login succeeds (200) with token
- Protected endpoints require valid JWT and matching host claims
- Product/inventory/payment method are merchant-scoped and created successfully
- Product create fails (422) when `category` is missing/empty
- Product list by category returns only products from the requested category

---

## Scenario 2.1: Admin category CRUD and delete guard

**Given** merchant host is resolvable

**When** admin:
1. Creates category via `POST /admin/categories`
2. Lists categories via `GET /admin/categories`
3. Updates category via `PATCH /admin/categories/{id}`
4. Tries deleting a category linked to active products via `DELETE /admin/categories/{id}`

**Then**:
- Create/list/update succeed with merchant-scoped category data
- Category names are normalized (trimmed/lowercased)
- Delete linked category fails (422) with validation error
- Deleting an unlinked category succeeds (200) with `{"deleted": true}`

---

## Scenario 3: Guest cart + order happy path

**Given** active merchant, available product inventory, and session UUID

**When** guest (no JWT):
1. Adds item via `POST /owner/cart/items`
2. Creates order via `POST /owner/orders`

**Then**:
- Cart item creation succeeds (200)
- Order creation succeeds (201)
- Order totals are computed from line subtotal + VAT
- Cart is marked inactive after order creation
- Frontend `session_id` is persisted in `cart.session_id` and copied to `order.session_id`

---

## Scenario 4: Owner pay order happy path

**Given** a pending unpaid order and valid owner JWT

**When** owner pays via `POST /owner/orders/{id}/pay`

**Then**:
- Payment succeeds (200)
- Order becomes paid
- Payment method must belong to same merchant (or `cash` default)

---

## Scenario 5: Cross-merchant isolation

**Given** two merchants A and B

**When** merchant A token is used against merchant B host/resources

**Then**:
- Request is rejected as unauthorized (401)
- No data mutation occurs across tenant boundary

---

## Scenario 6: Subscription inactive guard

**Given** merchant subscription status is not `trial` or `active`

**When** business endpoints are called under that host

**Then**:
- Request fails with subscription inactive error (`402`)
- No catalog/cart/order/payment mutations occur

---

## Scenario 7: Inventory reservation and stock rule

**Given** product has finite stock

**When** guest/owner adds cart item quantity exceeding available inventory

**Then**:
- Request fails with conflict (409)
- Message indicates insufficient stock

---

## Scenario 8: Empty cart cannot create order

**Given** cart with no items

**When** create order is called via `POST /owner/orders`

**Then**:
- Request fails (422)
- Validation indicates cart is empty

---

## Scenario 9: Delivery validation rules

**Given** order fulfillment is `delivery`

**When** location is missing/invalid coordinates

**Then**:
- Request fails (422)
- Validation indicates required/invalid location

**And for all merchant types**:
- Delivery location must be within at least one configured delivery area polygon
- If outside all configured delivery polygons, order creation must fail (422)

---

## Scenario 10: Order status transition matrix

**Given** an existing order and owner JWT

**When** status is updated via `PATCH /owner/orders/{id}/status`

**Then allowed transitions are enforced**:
- `pending -> confirmed|cancelled`
- `confirmed -> out_for_delivery|cancelled|refunded`
- `out_for_delivery -> completed|refunded`
- `completed -> refunded`

**And disallowed transitions fail** with (422)

**And** `refunded` is allowed only when order is already paid

---

## Scenario 11: Payment amount validation

**Given** unpaid order

**When** pay request amount is:
- `<= 0`
- not equal to order total

**Then**:
- Request fails (422)
- Validation error indicates invalid/mismatched amount

---

## Scenario 12: Payment method ownership validation

**Given** order belongs to merchant A

**When** pay request uses payment method of merchant B

**Then**:
- Request fails as unauthorized (401)

---

## Scenario 13: User registration + token lifecycle

**Given** an active merchant host

**When** a user:
1. Registers via `POST /users`
2. Logs in via `POST /login`
3. Renews token via `POST /renew-token`
4. Fetches profile via `GET /user/{uid}` using bearer token

**Then**:
- User is created (201)
- Login succeeds (200) with access/refresh tokens
- Token renew succeeds (200) with a fresh access token
- Authenticated profile lookup succeeds (200)

---

## Scenario 14: Branch coordinate validation

**Given** admin creates branch via `POST /admin/branches`

**When** `latitude`/`longitude` is outside valid bounds

**Then**:
- Request fails (422)
- Validation indicates invalid branch coordinates

---

## Scenario 15: Delivery area polygon validation and ownership

**Given** merchant A branch exists

**When** admin creates delivery area via `POST /admin/branches/{id}/delivery-areas` with:
- fewer than 3 points
- invalid lat/lng points
- branch ID belonging to another merchant

**Then**:
- Invalid polygon/coordinates fail with (422)
- Cross-merchant branch usage fails as unauthorized (401)
- No delivery area is created for invalid requests

---

## Scenario 16: VAT rule validation and override behavior

**Given** merchant has products and payment methods

**When** admin creates VAT rule via `POST /admin/vat-rules`:
- with invalid `payment_method_type` (not `cash|card`)
- with `vat_percent` outside `0..100`

**Then**:
- Request fails (422)

**And when** valid default and product-specific VAT rules exist:
- Product-specific rule overrides default for matching payment type
- Order/cart tax totals reflect the selected rule

---

## Scenario 17: Product discounts and add-on setup

**Given** owner JWT and existing product

**When** owner:
1. Creates discount via `POST /owner/products/{id}/discounts`
2. Creates add-on via `POST /owner/products/{id}/addons`

**Then**:
- Discount is created (201) and merchant-scoped
- Product add-on is created (201) and merchant-scoped

---

## Scenario 18: Add-on to cart support boundary

**Given** product add-ons exist for a product

**When** guest adds item via `POST /owner/cart/items`

**Then**:
- Request supports base cart item fields only (`session_id`, `product_id`, `quantity`, `vat_percent`, optional note/prescription)
- No API contract currently exists to attach add-ons to cart items
- Add-on pricing is therefore not part of current cart/order E2E assertions

---

## Scenario 19: Payment idempotency guard (already paid)

**Given** an order is already paid

**When** owner calls `POST /owner/orders/{id}/pay` again

**Then**:
- Request fails (422)
- Validation indicates order already paid

---

## Scenario 20: Payment method reference format validation

**Given** unpaid order

**When** `payment_method_id` is neither `cash` nor UUID

**Then**:
- Request fails (422)
- Validation indicates invalid payment method reference format

---

## Scenario 21: Order request enum validation

**Given** owner/guest creates order via `POST /owner/orders`

**When** `fulfillment_type` is not `pickup|delivery`

**Then**:
- Request fails (422)
- Validation indicates invalid fulfillment type

---

## Scenario 22: Invalid order status value validation

**Given** an existing order and owner JWT

**When** status update via `PATCH /owner/orders/{id}/status` uses unknown status value

**Then**:
- Request fails (422)
- Validation indicates invalid order status

---

## Scenario 23: Subscription default trial behavior

**Given** merchant has no subscription row

**When** business endpoints are called under that merchant host

**Then**:
- Merchant context resolves with `trial` status
- Calls proceed as active/trial (not blocked by 402)
- Behavior is distinct from explicit inactive statuses

---

## Suggested execution order

1. Scenario 1
2. Scenario 2
3. Scenario 3
4. Scenario 4
5. Scenarios 13 and 17 (auth lifecycle + catalog extensions)
6. Scenarios 14–16 (admin validations)
7. Scenarios 5–12 and 18–23 (negative/guard cases)

---

## Pass criteria

- All happy paths return expected success codes and persisted state
- All guard/negative paths fail with expected codes and no invalid side-effects
- Tenant boundary is never bypassed
- Guest flow works without JWT only on intended endpoints
- Token issuance/renew/profile auth chain works as expected
- VAT and delivery-area rules are validated and reflected in totals/serviceability
- Current add-on-to-cart limitation is explicit and verified against API contract
