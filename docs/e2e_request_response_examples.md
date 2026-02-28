# E2E Request/Response Examples

Base path: `/api/v1`

Use these as practical payload examples while executing [docs/e2e_test_scenarios.md](docs/e2e_test_scenarios.md).

## Common headers

- `Host: bakery-a.localhost` (tenant-scoped endpoints)
- `Authorization: Bearer <owner_access_token>` (owner-protected endpoints)
- `Content-Type: application/json`

---

## 1) Admin setup happy path

### POST `/admin/merchants`
Request
```json
{
  "name": "Bakery A",
  "slug": "bakery-a",
  "logo": "",
  "number": "",
  "address": "Main Road",
  "ntn": "",
  "domain": "bakery-a.localhost",
  "type": "bakery"
}
```
Response `201`
```json
{
  "id": "11111111-1111-1111-1111-111111111111",
  "name": "Bakery A",
  "slug": "bakery-a",
  "logo": "",
  "number": "",
  "address": "Main Road",
  "ntn": "",
  "domain": "bakery-a.localhost",
  "type": "bakery",
  "created_at": "2026-02-27T00:00:00Z"
}
```

### POST `/admin/branches`
Request
```json
{
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "Main Branch",
  "code": "BR-A-001",
  "address": "Main Road",
  "latitude": 24.8607,
  "longitude": 67.0011
}
```
Response `201`
```json
{
  "id": "22222222-2222-2222-2222-222222222222",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "Main Branch",
  "code": "BR-A-001",
  "address": "Main Road",
  "latitude": 24.8607,
  "longitude": 67.0011
}
```

### POST `/admin/subscriptions`
Request
```json
{
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "plan": "starter",
  "status": "active",
  "starts_at": "2026-02-27T00:00:00Z",
  "ends_at": "2026-03-27T00:00:00Z"
}
```
Response `201`
```json
{
  "id": "33333333-3333-3333-3333-333333333333",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "plan": "starter",
  "status": "active",
  "starts_at": "2026-02-27T00:00:00Z",
  "ends_at": "2026-03-27T00:00:00Z"
}
```

### POST `/admin/categories`
Request
```json
{
  "name": "cakes"
}
```
Response `201`
```json
{
  "id": "c1c1c1c1-c1c1-c1c1-c1c1-c1c1c1c1c1c1",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "cakes"
}
```

### GET `/admin/categories`
Response `200`
```json
[
  {
    "id": "c1c1c1c1-c1c1-c1c1-c1c1-c1c1c1c1c1c1",
    "merchant_id": "11111111-1111-1111-1111-111111111111",
    "name": "cakes"
  }
]
```

### PATCH `/admin/categories/{id}`
Request
```json
{
  "name": "desserts"
}
```
Response `200`
```json
{
  "id": "c1c1c1c1-c1c1-c1c1-c1c1-c1c1c1c1c1c1",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "desserts"
}
```

### DELETE `/admin/categories/{id}`
Response `200`
```json
{
  "deleted": true
}
```

---

## 2) Auth lifecycle

### POST `/users`
Request
```json
{
  "full_name": "Owner A",
  "email": "owner@bakery-a.com",
  "password": "secret123"
}
```
Response `201`
```json
{
  "uid": "44444444-4444-4444-4444-444444444444",
  "full_name": "Owner A",
  "email": "owner@bakery-a.com"
}
```

### POST `/login`
Request
```json
{
  "email": "owner@bakery-a.com",
  "password": "secret123"
}
```
Response `200`
```json
{
  "email": "owner@bakery-a.com",
  "access_token": "<jwt>",
  "refresh_token": "<jwt>",
  "access_token_expires_at": "2026-02-27T01:00:00Z",
  "refresh_token_expires_at": "2026-03-06T00:00:00Z"
}
```

### POST `/renew-token`
Request
```json
{
  "refresh_token": "<jwt>"
}
```
Response `200`
```json
{
  "access_token": "<new_jwt>",
  "access_token_expires_at": "2026-02-27T02:00:00Z"
}
```

### GET `/user/{uid}`
Response `200`
```json
{
  "uid": "44444444-4444-4444-4444-444444444444",
  "full_name": "Owner A",
  "email": "owner@bakery-a.com"
}
```

---

## 3) Owner catalog + inventory + payment methods

### POST `/owner/products`
Request
```json
{
  "name": "Chocolate Cake",
  "category": "cakes",
  "sku": "CAKE-001",
  "base_price": 1299,
  "is_preorder": false,
  "made_to_order": false,
  "requires_prescription": false,
  "available_for_delivery": true,
  "available_for_pickup": true
}
```
Response `201`
```json
{
  "id": "55555555-5555-5555-5555-555555555555",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "Chocolate Cake",
  "category": "cakes",
  "sku": "CAKE-001",
  "base_price": 1299
}
```

### GET `/owner/products`
Response `200`
```json
[
  {
    "id": "55555555-5555-5555-5555-555555555555",
    "merchant_id": "11111111-1111-1111-1111-111111111111",
    "name": "Chocolate Cake",
    "category": "cakes",
    "sku": "CAKE-001",
    "base_price": 1299,
    "is_preorder": false,
    "made_to_order": false,
    "requires_prescription": false,
    "available_for_delivery": true,
    "available_for_pickup": true
  },
  {
    "id": "56565656-5656-5656-5656-565656565656",
    "merchant_id": "11111111-1111-1111-1111-111111111111",
    "name": "Mint Lemonade",
    "category": "beverages",
    "sku": "BEV-001",
    "base_price": 399,
    "is_preorder": false,
    "made_to_order": false,
    "requires_prescription": false,
    "available_for_delivery": true,
    "available_for_pickup": true
  }
]
```

### GET `/owner/products?category=cakes`
Response `200`
```json
[
  {
    "id": "55555555-5555-5555-5555-555555555555",
    "merchant_id": "11111111-1111-1111-1111-111111111111",
    "name": "Chocolate Cake",
    "category": "cakes",
    "sku": "CAKE-001",
    "base_price": 1299,
    "is_preorder": false,
    "made_to_order": false,
    "requires_prescription": false,
    "available_for_delivery": true,
    "available_for_pickup": true
  }
]
```

Note: API payloads use category name strings. Internally, categories are normalized in the `category` table and linked via `product.category_id`.

### PUT `/owner/inventory/{product_id}`
Request
```json
{
  "in_stock": 50
}
```
Response `200`
```json
{
  "id": "abababab-abab-abab-abab-abababababab",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "in_stock": 50,
  "reserved": 0
}
```

### POST `/owner/payment-methods`
Request
```json
{
  "type": "card",
  "label": "Visa",
  "is_default": false
}
```
Response `201`
```json
{
  "id": "66666666-6666-6666-6666-666666666666",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "type": "card",
  "label": "Visa"
}
```

### GET `/owner/payment-methods`
Response `200`
```json
[
  {
    "id": "77777777-7777-7777-7777-777777777777",
    "type": "cash",
    "label": "Cash",
    "is_default": true
  },
  {
    "id": "66666666-6666-6666-6666-666666666666",
    "type": "card",
    "label": "Visa",
    "is_default": false
  }
]
```

---

## 4) Guest cart + order + payment

### POST `/owner/cart/items`
Request
```json
{
  "session_id": "88888888-8888-8888-8888-888888888888",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "quantity": 2,
  "vat_percent": 15,
  "note": "Less sugar"
}
```
Response `200`
```json
{
  "id": "99999999-9999-9999-9999-999999999999",
  "cart_id": "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "quantity": 2,
  "unit_price": 1299,
  "vat_percent": 15
}
```

### POST `/owner/orders`
Request
```json
{
  "cart_id": "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
  "payment_method_id": "cash",
  "fulfillment_type": "pickup"
}
```
Response `201`
```json
{
  "id": "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "session_id": "88888888-8888-8888-8888-888888888888",
  "status": "pending",
  "is_paid": false,
  "subtotal": 2598,
  "tax": 390,
  "total": 2988
}
```

### POST `/owner/orders/{id}/pay`
Request
```json
{
  "payment_method_id": "cash",
  "amount": 2988
}
```
Response `200`
```json
{
  "id": "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "payment_method_id": "77777777-7777-7777-7777-777777777777",
  "status": "pending",
  "is_paid": true,
  "paid_at": "2026-02-27T10:10:00Z"
}
```

---

## 5) Catalog extensions

### POST `/owner/products/{id}/discounts`
Request
```json
{
  "code": "DISC10",
  "name": "Discount 10",
  "type": "percentage",
  "value": 10,
  "starts_at": "2026-02-27T00:00:00Z",
  "ends_at": "2026-03-01T00:00:00Z"
}
```
Response `201`
```json
{
  "id": "cccccccc-cccc-cccc-cccc-cccccccccccc",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "code": "DISC10",
  "name": "Discount 10",
  "type": "percentage",
  "value": 10,
  "starts_at": "2026-02-27T00:00:00Z",
  "ends_at": "2026-03-01T00:00:00Z"
}
```

### POST `/owner/products/{id}/addons`
Request
```json
{
  "name": "Extra Cream",
  "price": 199
}
```
Response `201`
```json
{
  "id": "dddddddd-dddd-dddd-dddd-dddddddddddd",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "name": "Extra Cream",
  "price": 199
}
```

Note: current `POST /owner/cart/items` contract has no add-on list field, so add-ons are not attached to cart items in current API version.

---

## 6) Admin delivery areas + VAT rules

Delivery zones are not a standalone resource in current API. They are sent as polygon points in the `zones` array on delivery area APIs.

### POST `/admin/branches/{id}/delivery-areas`
Request
```json
{
  "name": "Zone A",
  "city": "Karachi",
  "zones": [
    { "lat": 24.939, "lng": 67.110 },
    { "lat": 24.939, "lng": 67.130 },
    { "lat": 24.925, "lng": 67.130 },
    { "lat": 24.925, "lng": 67.110 }
  ]
}
```
Response `201`
```json
{
  "id": "ffffffff-ffff-ffff-ffff-ffffffffffff",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "branch_id": "22222222-2222-2222-2222-222222222222",
  "name": "Zone A",
  "city": "Karachi",
  "zones": [
    { "lat": 24.939, "lng": 67.110 },
    { "lat": 24.939, "lng": 67.130 },
    { "lat": 24.925, "lng": 67.130 },
    { "lat": 24.925, "lng": 67.110 }
  ],
  "created_at": "2026-02-27T00:00:00Z"
}
```

### GET `/owner/delivery-areas`
Response `200`
```json
[
  {
    "id": "ffffffff-ffff-ffff-ffff-ffffffffffff",
    "branch_id": "22222222-2222-2222-2222-222222222222",
    "name": "Zone A",
    "city": "Karachi",
    "zones": [
      { "lat": 24.939, "lng": 67.110 },
      { "lat": 24.939, "lng": 67.130 },
      { "lat": 24.925, "lng": 67.130 },
      { "lat": 24.925, "lng": 67.110 }
    ]
  }
]
```

### POST `/admin/vat-rules`
Request (default payment type VAT)
```json
{
  "payment_method_type": "cash",
  "vat_percent": 15
}
```
Response `201`
```json
{
  "id": "12121212-1212-1212-1212-121212121212",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "product_id": null,
  "payment_method_type": "cash",
  "vat_percent": 15,
  "created_at": "2026-02-27T00:00:00Z"
}
```

---

## 7) Negative examples (guards)

### Inactive subscription guard
Example response `402`
```json
{
  "code": "subscription/inactive",
  "errors": "Subscription is not active"
}
```

### Cross-merchant token/resource mismatch
Example response `401`
```json
{
  "code": "auth/unauthorized",
  "errors": "invalid merchant context"
}
```

### Insufficient stock while adding cart item
Example response `409`
```json
{
  "code": "query/error",
  "errors": "insufficient stock"
}
```

### Empty cart on order create
Example response `422`
```json
{
  "code": "validation/error",
  "errors": {
    "cart_id": "cart is empty"
  }
}
```

### Invalid fulfillment type
Example response `422`
```json
{
  "code": "validation/error",
  "errors": {
    "fulfillment_type": "must be pickup or delivery"
  }
}
```

### Invalid payment method reference
Example response `422`
```json
{
  "code": "validation/error",
  "errors": {
    "payment_method_id": "must be cash or a valid uuid"
  }
}
```

### Payment amount mismatch
Example response `422`
```json
{
  "code": "validation/error",
  "errors": {
    "amount": "must match order total"
  }
}
```

### Already-paid order pay attempt
Example response `422`
```json
{
  "code": "validation/error",
  "errors": {
    "order": "order already paid"
  }
}
```

### Invalid order status transition/value
Example response `422`
```json
{
  "code": "validation/error",
  "errors": {
    "status": "invalid status transition"
  }
}
```

### Missing required product category
Example response `422`
```json
{
  "code": "validation/error",
  "errors": {
    "category": "The field is required"
  }
}
```
```