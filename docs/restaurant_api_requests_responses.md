# Restaurant API Request/Response Reference

Base path: `/api/v1`

This file is a restaurant-focused API guide using realistic payloads for menu, cart, order, and payment flows.

## Common Headers

- `Host: spice-hub.localhost`
- `Content-Type: application/json`
- `Authorization: Bearer <owner_access_token>` (for owner-protected endpoints)

## 1) Admin Setup

### POST `/admin/merchants`
Request
```json
{
  "name": "Spice Hub",
  "slug": "spice-hub",
  "logo": "",
  "number": "+92-300-0000000",
  "address": "Shahrah-e-Faisal, Karachi",
  "ntn": "",
  "domain": "spice-hub.localhost",
  "type": "restaurant"
}
```
Response `201`
```json
{
  "id": "uuid",
  "name": "Spice Hub",
  "slug": "spice-hub",
  "domain": "spice-hub.localhost",
  "type": "restaurant",
  "created_at": "2026-02-28T00:00:00Z"
}
```

### POST `/admin/branches`
Request
```json
{
  "merchant_id": "uuid",
  "name": "Clifton Branch",
  "code": "RST-CLF-01",
  "address": "Clifton Block 5, Karachi",
  "latitude": 24.8138,
  "longitude": 67.0297
}
```
Response `201`
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "Clifton Branch",
  "code": "RST-CLF-01",
  "address": "Clifton Block 5, Karachi",
  "latitude": 24.8138,
  "longitude": 67.0297
}
```

### POST `/admin/subscriptions`
Request
```json
{
  "merchant_id": "uuid",
  "plan": "starter",
  "status": "active",
  "starts_at": "2026-02-28T00:00:00Z",
  "ends_at": "2026-03-30T00:00:00Z"
}
```
Response `201`
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "plan": "starter",
  "status": "active",
  "starts_at": "2026-02-28T00:00:00Z",
  "ends_at": "2026-03-30T00:00:00Z"
}
```

## 2) Category Management (Admin)

### POST `/admin/categories`
Request
```json
{
  "name": "main-course"
}
```
Response `201`
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "main-course"
}
```

### GET `/admin/categories`
Response `200`
```json
[
  {
    "id": "uuid",
    "merchant_id": "uuid",
    "name": "main-course"
  },
  {
    "id": "uuid",
    "merchant_id": "uuid",
    "name": "beverages"
  }
]
```

### PATCH `/admin/categories/{id}`
Request
```json
{
  "name": "starters"
}
```
Response `200`
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "starters"
}
```

### DELETE `/admin/categories/{id}`
Response `200`
```json
{
  "deleted": true
}
```

## 3) Menu / Products (Owner)

### POST `/owner/products`
Request
```json
{
  "name": "Chicken Biryani",
  "category": "main-course",
  "sku": "RST-MAIN-001",
  "base_price": 799,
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
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "Chicken Biryani",
  "category": "main-course",
  "sku": "RST-MAIN-001",
  "base_price": 799
}
```

### GET `/owner/products?category=main-course`
Response `200`
```json
[
  {
    "id": "uuid",
    "merchant_id": "uuid",
    "name": "Chicken Biryani",
    "category": "main-course",
    "sku": "RST-MAIN-001",
    "base_price": 799,
    "is_preorder": false,
    "made_to_order": false,
    "requires_prescription": false,
    "available_for_delivery": true,
    "available_for_pickup": true
  }
]
```

## 4) Inventory + Payments (Owner)

### PUT `/owner/inventory/{product_id}`
Request
```json
{
  "in_stock": 100
}
```
Response `200`
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "product_id": "uuid",
  "in_stock": 100,
  "reserved": 0
}
```

### POST `/owner/payment-methods`
Request
```json
{
  "type": "card",
  "label": "HBL Debit",
  "is_default": false
}
```
Response `201`
```json
{
  "id": "uuid",
  "type": "card",
  "label": "HBL Debit",
  "is_default": false
}
```

## 5) Guest Cart + Order

### POST `/owner/cart/items`
Request
```json
{
  "session_id": "uuid",
  "product_id": "uuid",
  "quantity": 2,
  "vat_percent": 15,
  "note": "Less spicy"
}
```
Response `200`
```json
{
  "id": "uuid",
  "cart_id": "uuid",
  "product_id": "uuid",
  "quantity": 2,
  "unit_price": 799,
  "vat_percent": 15
}
```

### POST `/owner/orders` (Delivery)
Request
```json
{
  "cart_id": "uuid",
  "payment_method_id": "cash",
  "fulfillment_type": "delivery",
  "location": {
    "address_line": "Block 2, Gulistan-e-Jauhar",
    "city": "Karachi",
    "lat": 24.9180,
    "lng": 67.1340
  }
}
```
Response `201`
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "cart_id": "uuid",
  "status": "pending",
  "fulfillment_type": "delivery",
  "subtotal": 1598,
  "tax": 240,
  "total": 1838
}
```

### POST `/owner/orders/{id}/pay`
Request
```json
{
  "payment_method_id": "cash",
  "amount": 1838
}
```
Response `200`
```json
{
  "order_id": "uuid",
  "status": "confirmed"
}
```

## Notes

- Category is required for product creation.
- For restaurant merchants, keep `made_to_order` as `false`.
- Delivery works only when customer location is inside configured delivery-area polygons.
- Category is represented as a string in API payloads, but stored internally via normalized category records.
