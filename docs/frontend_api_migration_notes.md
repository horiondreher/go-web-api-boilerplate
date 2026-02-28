# Frontend API Migration Notes

Date: 2026-02-27

This note summarizes API and TypeScript SDK changes after OpenAPI regeneration.

## 1) New Admin Category APIs

Added endpoints:

- POST /admin/categories
- GET /admin/categories
- PATCH /admin/categories/{id}
- DELETE /admin/categories/{id}

## 2) New Admin Area/Zone APIs

Added endpoints:

- POST /admin/areas
- GET /admin/areas?city=...
- POST /admin/zones
- POST /admin/branches/{id}/service-zones

SDK surface (MerchantsApi):

- createCategory
- listCategories
- updateCategory
- deleteCategory
- createArea
- listAreas
- createZone
- assignBranchServiceZones

## 3) New Owner Session-Area and Availability APIs

Added endpoints:

- POST /owner/sessions/{id}/area
- POST /owner/delivery-availability

SDK models added:

- SetSessionAreaRequest
- SetSessionAreaResponse
- CheckDeliveryAvailabilityRequest
- CheckDeliveryAvailabilityResponse

## 4) Route Prefix Normalization in Generated SDK

Generated docs/models now reflect owner-prefixed paths consistently.

Examples:

- Inventory: PUT /owner/inventory/{id}
- Orders: POST /owner/orders, PATCH /owner/orders/{id}/status
- Payments: POST/GET /owner/payment-methods, POST /owner/orders/{id}/pay
- Products: POST /owner/products, POST /owner/products/{id}/discounts, POST /owner/products/{id}/addons

If your frontend previously called unprefixed generated methods/paths, re-run integration tests against the new client.

## 5) Payload Shape Updates Reflected in SDK

Notable model field updates now present in generated client:

- CreateProductRequest uses base_price mapping (basePrice in TS) instead of price.
- CreateProductRequest category remains a required string field.
- CreateCartItemRequest uses session_id mapping (sessionId in TS) and includes vat_percent (vatPercent in TS).
- CreateBranchRequest includes address, latitude, and longitude.

## 6) Category Normalization Note

- Product category is normalized in storage (`category` table + `product.category_id`).
- API contracts remain category-name based for backward compatibility.

## 7) Suggested Frontend Migration Checklist

1. Regenerate or pull latest generated/typescript-fetch.
2. Replace old API class imports/usages with current generated classes (including MerchantsApi for admin category and area/zone operations).
3. Update request payload keys to match current model types.
4. Validate owner flows (cart, order, payment, inventory) against owner-prefixed routes.
5. Add/refresh tests for category admin CRUD and linked-category delete validation.
6. Add/refresh tests for:
   - manual session area set
   - coordinate-based session area set
   - delivery availability true/false
