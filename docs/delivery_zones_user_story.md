# Delivery Zones User Story Tracker

Status: Draft
Owner: Product + Backend
Last Updated: 2026-02-27

## Working Rule (agreed)
Before any test-case or implementation change:
1. Confirm JSON request/response for impacted APIs.
2. Get your approval.
3. Then update tests.
4. Then update code.

---

## User Story
As a restaurant platform,
I want to define multiple geographic areas (with coordinates), group them into a zone,
and check deliverability before order creation by resolving/storing customer area in session,
so that I can immediately tell if restaurant delivery is available.

---

## Domain Language
- Area: A named polygon with coordinates (example: `Gulistan-e-Jauhar Block 1`, `Gulistan-e-Jauhar Block 2`).
- Zone: A logical group of one or more Areas.
- Restaurant Delivery Scope: One or more Zones assigned to a restaurant/branch.
- Customer Location: Lat/Lng from frontend (example: `20,70`).

---

## Example from story
- Areas
  - `Gulistan-e-Jauhar Block 1` with polygon points
  - `Gulistan-e-Jauhar Block 2` with polygon points
- Zone `Jauhar` contains:
  - Block 1
  - Block 2
- Restaurant delivers in Zone `Jauhar`.
- Customer opens app.
- System shows area list first.
- Customer either:
  1) selects area manually from dropdown, or
  2) sends coordinates that map to an area.
- System stores selected/resolved area against `session_id`.
- System checks whether this area exists in restaurant delivery zones.
- Response is boolean: `deliverable = true|false`.

---

## Functional Requirements
1. System supports creating multiple Areas with names + polygon coordinates.
2. System supports creating a Zone with multiple Areas.
3. System supports assigning Zone(s) to a restaurant branch.
4. On customer arrival, system provides area list for manual selection.
5. If coordinates are provided, system resolves coordinates to an Area.
6. System stores selected/resolved Area against `session_id`.
7. System checks if stored/resolved Area belongs to branch assigned Zone(s).
8. System returns `deliverable: true|false` for availability check.

---

## Non-Functional / Validation Rules
- Polygon must have at least 3 points.
- Coordinates range:
  - lat: `-90..90`
  - lng: `-180..180`
- Tenant isolation:
  - merchant A cannot use merchant B areas/zones.
- Deterministic behavior for boundary points (edge/vertex) must be explicitly defined in tests.

---

## API Contract Draft (JSON-first)
Note: This section is the source of truth before tests/code updates.

### 1) Create Area
`POST /api/v1/admin/areas`

Request
```json
{
  "name": "Gulistan-e-Jauhar Block 1",
  "city": "Karachi",
  "polygon": [
    {"lat": 24.9209, "lng": 67.1312},
    {"lat": 24.9209, "lng": 67.1380},
    {"lat": 24.9150, "lng": 67.1380},
    {"lat": 24.9150, "lng": 67.1312}
  ]
}
```

Response `201`
```json
{
  "id": "uuid",
  "merchant_id": "uuid",
  "name": "Gulistan-e-Jauhar Block 1",
  "city": "Karachi",
  "polygon": [
    {"lat": 24.9209, "lng": 67.1312},
    {"lat": 24.9209, "lng": 67.1380},
    {"lat": 24.9150, "lng": 67.1380},
    {"lat": 24.9150, "lng": 67.1312}
  ],
  "created_at": "2026-02-27T00:00:00Z"
}
```

### 2) Create Zone (with multiple area IDs)
`POST /api/v1/admin/zones`

Request
```json
{
  "name": "Jauhar",
  "city": "Karachi",
  "area_ids": ["area_uuid_block1", "area_uuid_block2"]
}
```

Response `201`
```json
{
  "id": "zone_uuid",
  "merchant_id": "uuid",
  "name": "Jauhar",
  "city": "Karachi",
  "area_ids": ["area_uuid_block1", "area_uuid_block2"],
  "created_at": "2026-02-27T00:00:00Z"
}
```

### 3) Assign Zone to Branch
`POST /api/v1/admin/branches/{branch_id}/service-zones`

Request
```json
{
  "zone_ids": ["zone_uuid"]
}
```

Response `200`
```json
{
  "branch_id": "branch_uuid",
  "zone_ids": ["zone_uuid"]
}
```

### 4) List Areas (customer entry step)
`GET /api/v1/owner/areas?city=Karachi`

Response `200`
```json
[
  {
    "id": "area_uuid_block1",
    "name": "Gulistan-e-Jauhar Block 1",
    "city": "Karachi"
  },
  {
    "id": "area_uuid_block2",
    "name": "Gulistan-e-Jauhar Block 2",
    "city": "Karachi"
  }
]
```

### 5) Save/Resolve Area in Session
`POST /api/v1/owner/sessions/{session_id}/area`

Request (manual dropdown selection)
```json
{
  "area_id": "area_uuid_block2"
}
```

Request (GPS coordinates)
```json
{
  "coordinates": {
    "lat": 24.9160,
    "lng": 67.1360
  }
}
```

Response `200`
```json
{
  "session_id": "session_uuid",
  "area_id": "area_uuid_block2",
  "area_name": "Gulistan-e-Jauhar Block 2",
  "resolution_source": "manual"
}
```

Response `200` (GPS flow)
```json
{
  "session_id": "session_uuid",
  "area_id": "area_uuid_block2",
  "area_name": "Gulistan-e-Jauhar Block 2",
  "resolution_source": "coordinates"
}
```

Error `422` (coordinates outside all areas)
```json
{
  "code": "validation/error",
  "errors": {
    "coordinates": "outside known areas"
  }
}
```

### 6) Delivery Availability Check (boolean)
`POST /api/v1/owner/delivery-availability`

Request
```json
{
  "session_id": "session_uuid"
}
```

Response `200` (deliverable)
```json
{
  "deliverable": true
}
```

Response `200` (not deliverable)
```json
{
  "deliverable": false
}
```

### 7) Order Create (delivery) - optional later step
`POST /api/v1/owner/orders`

Request (delivery)
```json
{
  "cart_id": "uuid",
  "payment_method_id": "cash",
  "fulfillment_type": "delivery",
  "location": {
    "address_line": "Block 2, Gulistan-e-Jauhar",
    "city": "Karachi",
    "lat": 24.9160,
    "lng": 67.1360
  }
}
```

Response `201`
```json
{
  "id": "order_uuid",
  "status": "pending",
  "fulfillment_type": "delivery",
  "total": 2875
}
```

Error `422`
```json
{
  "code": "validation/error",
  "errors": {
    "location": "outside service area"
  }
}
```

---

## Acceptance Criteria
- [ ] Can create at least 2 areas for Jauhar blocks with valid polygons.
- [ ] Can create 1 zone containing both area IDs.
- [ ] Can assign the zone to a branch.
- [ ] Area list is returned to customer before order.
- [ ] Manual dropdown area selection is stored against `session_id`.
- [ ] Coordinates can resolve to an area and are stored against `session_id`.
- [ ] Availability API returns only `deliverable: true|false`.
- [ ] Area in assigned zone returns `true`.
- [ ] Area outside assigned zones returns `false`.
- [ ] Merchant isolation is enforced for areas/zones/assignments.

---

## Test Case Backlog (to be finalized after JSON approval)
- Detailed cases moved to [docs/delivery_zones_test_cases.md](docs/delivery_zones_test_cases.md).
- [ ] Area creation valid/invalid polygon.
- [ ] Zone creation with multiple areas.
- [ ] Zone assignment to branch.
- [ ] List areas for customer entry.
- [ ] Session area save via dropdown selection.
- [ ] Session area resolve via coordinates.
- [ ] Delivery availability true when area belongs to assigned zone.
- [ ] Delivery availability false when area does not belong to assigned zones.
- [ ] Boundary behavior (edge/vertex).
- [ ] Cross-merchant isolation.

---

## Change Log
- 2026-02-27: Initial story tracker created from your scenario (areas -> zones -> branch delivery check).
- 2026-02-27: Flow updated to area-first session-based availability check (dropdown or coordinates), boolean response before order.
- 2026-02-27: Added dedicated test case tracker file with JSON-aligned scenarios.

## Notes
- If you update this file, I will align test cases first, then code changes, following the JSON-first rule.
