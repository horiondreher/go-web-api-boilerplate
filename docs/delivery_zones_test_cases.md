# Delivery Zones Test Cases

Status: Draft
Last Updated: 2026-02-27
Reference Story: [docs/delivery_zones_user_story.md](docs/delivery_zones_user_story.md)

## Rule
Use JSON contract from story first, then update tests, then update implementation.

---

## TC-01 Create Area (Valid Polygon)
- Given merchant context is valid
- When `POST /api/v1/admin/areas` with 4 valid points
- Then response is `201`
- And area is returned with same polygon points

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

Expected Response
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

---

## TC-02 Create Area (Invalid Polygon)
- Given polygon has less than 3 points
- When `POST /api/v1/admin/areas`
- Then response is `422`

Expected Error
```json
{
  "code": "validation/error",
  "errors": {
    "polygon": "must include at least 3 points"
  }
}
```

---

## TC-03 Create Zone with Multiple Areas
- Given area block 1 and block 2 exist
- When `POST /api/v1/admin/zones` with both `area_ids`
- Then response is `201` and includes both area IDs

---

## TC-04 Assign Zone to Branch
- Given zone exists
- When `POST /api/v1/admin/branches/{branch_id}/service-zones`
- Then response is `200` with assigned `zone_ids`

---

## TC-05 List Areas for Customer Dropdown
- Given multiple areas exist in Karachi
- When `GET /api/v1/owner/areas?city=Karachi`
- Then response is `200` with list of selectable areas
- And each area has `id`, `name`, `city`

---

## TC-06 Session Area Save (Manual Dropdown)
- Given customer selected block 2 manually
- When `POST /api/v1/owner/sessions/{session_id}/area` with `area_id`
- Then response is `200`
- And session is associated with selected area

Request
```json
{ "area_id": "area_uuid_block2" }
```

Expected Response
```json
{
  "session_id": "session_uuid",
  "area_id": "area_uuid_block2",
  "area_name": "Gulistan-e-Jauhar Block 2",
  "resolution_source": "manual"
}
```

---

## TC-07 Session Area Resolve (Coordinates)
- Given coordinates are inside block 2 polygon
- When `POST /api/v1/owner/sessions/{session_id}/area` with coordinates
- Then response is `200`
- And resolved area is block 2

Request
```json
{
  "coordinates": {
    "lat": 24.9160,
    "lng": 67.1360
  }
}
```

Expected Response
```json
{
  "session_id": "session_uuid",
  "area_id": "area_uuid_block2",
  "area_name": "Gulistan-e-Jauhar Block 2",
  "resolution_source": "coordinates"
}
```

---

## TC-08 Session Area Resolve (Outside Known Areas)
- Given coordinates are not in any known polygon
- When `POST /api/v1/owner/sessions/{session_id}/area`
- Then response is `422`

Expected Error
```json
{
  "code": "validation/error",
  "errors": {
    "coordinates": "outside known areas"
  }
}
```

---

## TC-09 Delivery Availability True
- Given session area is block 2
- And restaurant branch has zone containing block 2
- When `POST /api/v1/owner/delivery-availability` with `session_id`
- Then response is `200` and `deliverable=true`

Request
```json
{ "session_id": "session_uuid" }
```

Expected Response
```json
{ "deliverable": true }
```

---

## TC-10 Delivery Availability False
- Given session area is not in assigned restaurant zones
- When `POST /api/v1/owner/delivery-availability` with `session_id`
- Then response is `200` and `deliverable=false`

Expected Response
```json
{ "deliverable": false }
```

---

## TC-11 Merchant Isolation
- Given merchant A and merchant B
- When merchant A references merchant B area/zone IDs
- Then response is `401` and no assignment/mutation occurs

---

## TC-12 Boundary Point Policy
- Given coordinate lies exactly on polygon edge or vertex
- When resolving area by coordinates
- Then behavior follows defined policy (must be fixed and deterministic)
- Suggested policy: treat boundary as inside

---

## Execution Order
1. TC-01, TC-02
2. TC-03, TC-04
3. TC-05
4. TC-06, TC-07, TC-08
5. TC-09, TC-10
6. TC-11, TC-12
