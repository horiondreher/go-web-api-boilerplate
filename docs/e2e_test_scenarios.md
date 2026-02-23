# E2E Business Rules Test Checklist

Base API path: `/api/v1`

## Scope

Covers end-to-end business rules for:
- Admin setup
- Owner protected operations
- Guest checkout
- Order lifecycle and payment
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
2. Creates product via `POST /owner/products`
3. Sets inventory via `PUT /owner/inventory/{id}`
4. Creates payment method via `POST /owner/payment-methods`
5. Lists payment methods via `GET /owner/payment-methods`

**Then**:
- Login succeeds (200) with token
- Protected endpoints require valid JWT and matching host claims
- Product/inventory/payment method are merchant-scoped and created successfully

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
- Delivery location must be within at least one branch delivery radius (`delivery_radius_km`)
- If outside all branch radii, order creation must fail (422)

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

## Suggested execution order

1. Scenario 1
2. Scenario 2
3. Scenario 3
4. Scenario 4
5. Scenarios 5–12 (negative/guard cases)

---

## Pass criteria

- All happy paths return expected success codes and persisted state
- All guard/negative paths fail with expected codes and no invalid side-effects
- Tenant boundary is never bypassed
- Guest flow works without JWT only on intended endpoints
