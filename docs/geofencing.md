# Geofencing and Area Resolution

This project now includes a shared geospatial utility at `internal/geo` used by:
- `CreateArea` / `CreateDeliveryArea` validation
- session coordinate → area resolution
- order delivery branch resolution

## Area Payload

Use polygons with at least 3 valid points:

```json
{
  "name": "Gulistan e jauhar 1",
  "city": "Karachi",
  "polygon": [
    { "lat": 24.9209, "lng": 67.1312 },
    { "lat": 24.9209, "lng": 67.1380 },
    { "lat": 24.9150, "lng": 67.1380 },
    { "lat": 24.9150, "lng": 67.1312 }
  ]
}
```

The polygon can optionally be closed (last point equal to first point). The service normalizes it before storage.

## Current Matching Strategy

1. Validate coordinates and polygon shape
2. Decode polygon from JSON
3. Bounding-box pre-filter
4. Boundary-aware point-in-polygon check
5. Merchant deliverability check before selecting area
6. For branch selection, require delivery location to fall within at least one configured delivery-area polygon

## Production Recommendation

For moderate volume, current in-app matching is sufficient and keeps operational complexity low.

For high scale and large polygon catalogs (many cities/merchants), prefer PostGIS:
- Store polygons as `geometry(Polygon, 4326)`
- Store points as `geometry(Point, 4326)`
- Use `ST_Contains` / `ST_Intersects`
- Add a `GIST` index on geometry columns

This reduces application-level scanning and moves spatial indexing to PostgreSQL.
