# Karachi Area Data Pipeline

This solves the "where do I get all coordinates and names?" problem without manual polygon drawing.

## Recommended source strategy

1. **Bootstrap quickly from OpenStreetMap (OSM)**
   - Use OSM names + geocoded polygons to seed your `areas` table.
   - Fast for initial setup and demos.
2. **Replace/merge with authoritative GIS boundaries**
   - For production billing and delivery decisions, use official shapefiles/GeoJSON from city/provincial GIS/open-data providers (when available).
   - Import them via `scripts/import_areas_geo.py --geojson ...`.

## End-to-end workflow

### 1) Install geo import dependencies

```powershell
pip install -r scripts/requirements_geo_import.txt
```

### 2) Build Karachi area name queries (auto)

```powershell
python scripts/build_karachi_queries.py --output scripts/karachi_queries.txt --include-jauhar-blocks
```

This creates one query per line, e.g.:
- `Gulshan-e-Iqbal, Karachi, Pakistan`
- `Gulistan-e-Jauhar Block 12, Karachi, Pakistan`

### 3) Convert those queries into area payloads (dry run)

```powershell
python scripts/import_areas_geo.py --queries-file scripts/karachi_queries.txt --city Karachi --dry-run > scripts/karachi_payloads.jsonl
```

### 4) Import into API

```powershell
python scripts/import_areas_geo.py --queries-file scripts/karachi_queries.txt --city Karachi --api-base http://localhost:8080/api/v1
```

## Higher-quality import path (preferred for production)

If you get official Karachi boundaries as GeoJSON/shapefile:

```powershell
python scripts/import_areas_geo.py --geojson path/to/karachi_areas.geojson --name-field NAME --city Karachi --api-base http://localhost:8080/api/v1
```

## Important quality checks

- Keep `--dry-run` first and inspect names/polygons.
- Verify missing or weird polygons (very small/incorrect geometries can occur in public geocoders).
- For critical areas, maintain a curated overrides file and re-import.
- Use `--name-field` when your GIS file has a trusted name column (e.g., `NAME`, `UC_NAME`).

## Why this works

- You stop manually writing polygon points.
- You get a repeatable pipeline for Karachi area onboarding.
- You can start with OSM and progressively replace with authoritative geometry.
