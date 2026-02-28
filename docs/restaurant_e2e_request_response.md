# Restaurant E2E Request/Response Walkthrough

Base path: `/api/v1`

This is a full happy-path sample for a restaurant tenant from setup to paid order.

## Step 1: Create Restaurant Merchant

### Request: `POST /admin/merchants`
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

### Response `201`
```json
{
  "id": "11111111-1111-1111-1111-111111111111",
  "name": "Spice Hub",
  "slug": "spice-hub",
  "domain": "spice-hub.localhost",
  "type": "restaurant"
}
```

## Step 2: Create Branch + Subscription

### Request: `POST /admin/branches`
```json
{
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "Clifton Branch",
  "code": "RST-CLF-01",
  "address": "Clifton Block 5, Karachi",
  "latitude": 24.8138,
  "longitude": 67.0297
}
```

### Response `201`
```json
{
  "id": "22222222-2222-2222-2222-222222222222",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "Clifton Branch",
  "code": "RST-CLF-01"
}
```

### Request: `POST /admin/subscriptions`
```json
{
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "plan": "starter",
  "status": "active",
  "starts_at": "2026-02-28T00:00:00Z",
  "ends_at": "2026-03-30T00:00:00Z"
}
```

### Response `201`
```json
{
  "id": "33333333-3333-3333-3333-333333333333",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "status": "active"
}
```

## Step 3: Create Category + Product

### Request: `POST /admin/categories`
```json
{
  "name": "main-course"
}
```

### Response `201`
```json
{
  "id": "44444444-4444-4444-4444-444444444444",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "main-course"
}
```

### Request: `POST /owner/products`
Headers:
- `Host: spice-hub.localhost`
- `Authorization: Bearer <owner_access_token>`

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

### Response `201`
```json
{
  "id": "55555555-5555-5555-5555-555555555555",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "name": "Chicken Biryani",
  "category": "main-course",
  "sku": "RST-MAIN-001",
  "base_price": 799
}
```

## Step 4: Add Inventory

### Request: `PUT /owner/inventory/55555555-5555-5555-5555-555555555555`
```json
{
  "in_stock": 100
}
```

### Response `200`
```json
{
  "id": "66666666-6666-6666-6666-666666666666",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "in_stock": 100,
  "reserved": 0
}
```

## Step 5: Guest Adds to Cart

### Request: `POST /owner/cart/items`
```json
{
  "session_id": "77777777-7777-7777-7777-777777777777",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "quantity": 2,
  "vat_percent": 15,
  "note": "Less spicy"
}
```

### Response `200`
```json
{
  "id": "88888888-8888-8888-8888-888888888888",
  "cart_id": "99999999-9999-9999-9999-999999999999",
  "product_id": "55555555-5555-5555-5555-555555555555",
  "quantity": 2,
  "unit_price": 799,
  "vat_percent": 15
}
```

## Step 6: Guest Creates Delivery Order

### Request: `POST /owner/orders`
```json
{
  "cart_id": "99999999-9999-9999-9999-999999999999",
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

### Response `201`
```json
{
  "id": "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
  "merchant_id": "11111111-1111-1111-1111-111111111111",
  "cart_id": "99999999-9999-9999-9999-999999999999",
  "status": "pending",
  "fulfillment_type": "delivery",
  "subtotal": 1598,
  "tax": 240,
  "total": 1838
}
```

## Step 7: Owner Marks Payment

### Request: `POST /owner/orders/aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa/pay`
```json
{
  "payment_method_id": "cash",
  "amount": 1838
}
```

### Response `200`
```json
{
  "order_id": "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
  "status": "confirmed"
}
```

## Useful Failure Examples

### Missing category on product create (`422`)
```json
{
  "code": "validation/error",
  "errors": {
    "category": "The field is required"
  }
}
```

### Delivery outside configured polygons (`422`)
```json
{
  "code": "validation/error",
  "errors": {
    "location": "outside service area"
  }
}
```
