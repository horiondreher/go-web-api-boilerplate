# API Request/Response Reference

Base path: /api/v1

Error response shape (all endpoints):
```json
{
  "code": "string",
  "errors": "string | object | array"
}
```

## 1) Merchants (public)

### POST /admin/merchants
Request:
```json
{
  "name": "Continental Bakery",
  "slug": "continental-bakery",
  "logo": "",
  "number": "",
  "address": "",
  "ntn": "",
  "domain": "continental-bakery.localhost",
  "type": "bakery"
}
```
Response 201:
```json
{
  "id": "uuid",
  "name": "Continental Bakery",
  "slug": "continental-bakery",
  "logo": "",
  "number": "",
  "address": "",
  "ntn": "",
  "domain": "continental-bakery.localhost",
  "type": "bakery",
  "created_at": "2026-02-23T00:00:00Z"
}
```

## 2) Branches (public)

### POST /admin/branches
Request:
```json
{
  "merchant_id": "uuid",
  "name": "Main Branch",
  "code": "BR001",
  "address": "221B Main Street, Karachi",
  "latitude": 24.8607,
  "longitude": 67.0011
}
```
Response 201:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "Main Branch",
  "code": "BR001",
  "address": "221B Main Street, Karachi",
  "latitude": 24.8607,
  "longitude": 67.0011
}
```

### POST /admin/branches/{id}/delivery-areas
Request:
```json
{
  "name": "Gulistan-e-Jauhar",
  "city": "Karachi",
  "zone_id": "uuid"
}
```
Response 201:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "branch_id": "uuid",
  "name": "Gulistan-e-Jauhar",
  "city": "Karachi",
  "zones": [
    { "lat": 24.939, "lng": 67.110 },
    { "lat": 24.939, "lng": 67.130 },
    { "lat": 24.925, "lng": 67.130 },
    { "lat": 24.925, "lng": 67.110 }
  ],
  "created_at": "2026-02-23T00:00:00Z"
}
```

### GET /owner/delivery-areas?city=Karachi
Returns merchant delivery areas filtered by city (optional query param).

Response 200:
```json
[
  {
    "id": "uuid",
    "branch_id": "uuid",
    "name": "Jauhar",
    "city": "Karachi",
    "zones": [
      { "lat": 24.9209, "lng": 67.1312 },
      { "lat": 24.9209, "lng": 67.1458 },
      { "lat": 24.9082, "lng": 67.1458 },
      { "lat": 24.9082, "lng": 67.1312 }
    ]
  }
]
```

## 2.1) Categories (admin)

Host header required: merchant domain

### POST /admin/categories
Request:
```json
{
  "name": "cakes"
}
```
Response 201:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "cakes"
}
```

### GET /admin/categories
Response 200:
```json
[
  {
    "id": "uuid",
    "merchant_id": "uuid",
    "name": "cakes"
  },
  {
    "id": "uuid",
    "merchant_id": "uuid",
    "name": "beverages"
  }
]
```

### PATCH /admin/categories/{id}
Request:
```json
{
  "name": "desserts"
}
```
Response 200:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "desserts"
}
```

### DELETE /admin/categories/{id}
Response 200:
```json
{
  "deleted": true
}
```

## 3) Subscriptions (public)

### POST /admin/subscriptions
Request:
```json
{
  "merchant_id": "uuid",
  "plan": "starter",
  "status": "active",
  "starts_at": "2026-02-23T00:00:00Z",
  "ends_at": "2026-03-25T00:00:00Z"
}
```
Response 201:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "plan": "starter",
  "status": "active",
  "starts_at": "2026-02-23T00:00:00Z",
  "ends_at": "2026-03-25T00:00:00Z"
}
```

## 3.1) VAT Rules (public)

### POST /admin/vat-rules
Host header required: merchant domain

Request (merchant default rule per payment type):
```json
{
  "payment_method_type": "cash",
  "vat_percent": 15
}
```

Request (product-specific override):
```json
{
  "product_id": "uuid",
  "payment_method_type": "card",
  "vat_percent": 8
}
```

Response 201:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "product_id": null,
  "payment_method_type": "cash",
  "vat_percent": 15,
  "created_at": "2026-02-23T00:00:00Z"
}
```

## 4) Users + Auth

### POST /users
Host header required: merchant domain (example: bakery-a.localhost)

Request:
```json
{
  "full_name": "John Doe",
  "email": "john@example.com",
  "password": "secret123"
}
```
Response 201:
```json
{
  "uid": "uuid",
  "full_name": "John Doe",
  "email": "john@example.com"
}
```

### POST /login
Host header required: merchant domain

Request:
```json
{
  "email": "john@example.com",
  "password": "secret123"
}
```
Response 200:
```json
{
  "email": "john@example.com",
  "access_token": "jwt",
  "refresh_token": "jwt",
  "access_token_expires_at": "2026-02-23T01:00:00Z",
  "refresh_token_expires_at": "2026-03-01T00:00:00Z"
}
```

### POST /renew-token
Request:
```json
{
  "refresh_token": "jwt"
}
```
Response 200:
```json
{
  "access_token": "jwt",
  "access_token_expires_at": "2026-02-23T01:00:00Z"
}
```

### GET /user/{uid}
Auth required: Bearer token

Response 200:
```json
{
  "uid": "uuid",
  "full_name": "John Doe",
  "email": "john@example.com"
}
```

## 5) Products

### POST /owner/products
Auth required: Bearer token + merchant claims

Request:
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
Response 201:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "Chocolate Cake",
  "category": "cakes",
  "sku": "CAKE-001",
  "base_price": 1299
}
```

### GET /owner/products?category=cakes
Auth required: Bearer token + merchant claims

Response 200:
```json
[
  {
    "id": "uuid",
    "merchant_id": "uuid",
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

### POST /owner/products/{id}/discounts
Auth required

Request:
```json
{
  "code": "DISC10",
  "name": "Discount 10",
  "type": "percentage",
  "value": 10,
  "starts_at": "2026-02-23T00:00:00Z",
  "ends_at": "2026-02-28T23:59:59Z"
}
```
Response 201:
```json
{
  "id": "uuid",
  "product_id": "uuid",
  "code": "DISC10",
  "name": "Discount 10",
  "type": "percentage",
  "value": 10,
  "starts_at": "2026-02-23T00:00:00Z",
  "ends_at": "2026-02-28T23:59:59Z"
}
```

### POST /owner/products/{id}/addons
Auth required

Request:
```json
{
  "name": "Extra Cream",
  "price": 199
}
```
Response 201:
```json
{
  "id": "uuid",
  "product_id": "uuid",
  "name": "Extra Cream",
  "price": 199
}
```

## 6) Inventory

### PUT /owner/inventory/{id}
Auth required

Request:
```json
{
  "in_stock": 50
}
```
Response 200:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "product_id": "uuid",
  "in_stock": 50,
  "reserved": 0
}
```

## 7) Cart (Guest Session)

### POST /owner/cart/items
No auth required (guest or logged-in)

Request:
```json
{
  "session_id": "uuid",
  "product_id": "uuid",
  "quantity": 2,
  "vat_percent": 15,
  "note": "Less sugar",
  "prescription_ref": null
}
```
Response 200:
```json
{
  "id": "uuid",
  "cart_id": "uuid",
  "product_id": "uuid",
  "quantity": 2,
  "unit_price": 1299,
  "vat_percent": 15
}
```

## 8) Orders

### POST /owner/orders
No auth required (guest or logged-in)

Request (pickup):
```json
{
  "cart_id": "uuid",
  "payment_method_id": "cash",
  "fulfillment_type": "pickup"
}
```
Request (delivery):
```json
{
  "cart_id": "uuid",
  "payment_method_id": "cash",
  "fulfillment_type": "delivery",
  "location": {
    "address_line": "221B Main Street",
    "city": "Karachi",
    "lat": 24.8607,
    "lng": 67.0011
  }
}
```
Response 201:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "cart_id": "uuid",
  "status": "pending",
  "fulfillment_type": "delivery",
  "subtotal": 2598,
  "tax": 390,
  "total": 2988
}
```

### PATCH /owner/orders/{id}/status
Auth required

Request:
```json
{
  "status": "confirmed"
}
```
Response 200:
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "cart_id": "uuid",
  "status": "confirmed",
  "fulfillment_type": "pickup",
  "subtotal": 2598,
  "tax": 390,
  "total": 2988
}
```

## 8.1) Delivery Areas (Public)

### GET /owner/delivery-areas
No auth required (host scoped)

Response 200:
```json
[
  {
    "id": "uuid",
    "branch_id": "uuid",
    "name": "Gulistan-e-Jauhar",
    "city": "Karachi",
    "zones": [
      { "lat": 24.939, "lng": 67.110 },
      { "lat": 24.939, "lng": 67.130 },
      { "lat": 24.925, "lng": 67.130 },
      { "lat": 24.925, "lng": 67.110 }
    ]
  },
  {
    "id": "uuid",
    "branch_id": "uuid",
    "name": "PECHS",
    "city": "Karachi",
    "zones": [
      { "lat": 24.920, "lng": 67.090 },
      { "lat": 24.920, "lng": 67.100 },
      { "lat": 24.910, "lng": 67.100 },
      { "lat": 24.910, "lng": 67.090 }
    ]
  }
]
```

## 9) Payment Methods

### POST /owner/payment-methods
Auth required

Request:
```json
{
  "type": "card",
  "label": "Visa **** 4242",
  "is_default": false
}
```
Response 201:
```json
{
  "id": "uuid-or-cash",
  "type": "card",
  "label": "Visa **** 4242",
  "is_default": false
}
```

### GET /owner/payment-methods
Auth required

Response 200:
```json
[
  {
    "id": "cash",
    "type": "cash",
    "label": "Cash",
    "is_default": true
  },
  {
    "id": "uuid",
    "type": "card",
    "label": "Visa **** 4242",
    "is_default": false
  }
]
```

## 10) Pay Order

### POST /owner/orders/{id}/pay
Auth required

Request:
```json
{
  "payment_method_id": "cash",
  "amount": 2988
}
```
Response 200:
```json
{
  "order_id": "uuid",
  "status": "confirmed"
}
```

---

## Notes

- Guest checkout endpoints (`POST /owner/cart/items`, `POST /owner/orders`) resolve merchant from host only.
- Authenticated owner endpoints resolve merchant from host and JWT claims.
- Cross-merchant access returns unauthorized.
- Business endpoints can return subscription-inactive responses depending on subscription status.
- Frontend `session_id` is persisted in backend cart (`cart.session_id`) and copied into order (`order.session_id`) at checkout.
- Delivery orders are allowed when the location falls in at least one configured delivery-area zone for a branch.
- Named delivery areas can be populated per branch via `POST /admin/branches/{id}/delivery-areas` and fetched via `GET /owner/delivery-areas`.
- Product category is required in API payloads and returned as a category name string.
- Categories are normalized in storage (`category` table + `product.category_id`) and can be managed via `/admin/categories` CRUD.
- VAT is resolved by payment type using `POST /admin/vat-rules` (supports merchant default and product-specific overrides).
- For exact validation/error variations, check tests in internal/adapters/http/v1.
