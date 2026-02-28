package geo

import (
	"errors"
	"math"
)

const (
	minLat = -90.0
	maxLat = 90.0
	minLng = -180.0
	maxLng = 180.0

	epsilon       = 1e-9
	earthRadiusKM = 6371.0
)

var (
	ErrInvalidPoint       = errors.New("invalid coordinate point")
	ErrInvalidPolygon     = errors.New("invalid polygon")
	ErrInsufficientPoints = errors.New("polygon must include at least 3 points")
)

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type bounds struct {
	minLat float64
	maxLat float64
	minLng float64
	maxLng float64
}

type Polygon struct {
	points []Point
	bbox   bounds
}

func IsValidPoint(point Point) bool {
	if math.IsNaN(point.Lat) || math.IsNaN(point.Lng) {
		return false
	}
	if math.IsInf(point.Lat, 0) || math.IsInf(point.Lng, 0) {
		return false
	}
	if point.Lat < minLat || point.Lat > maxLat {
		return false
	}
	if point.Lng < minLng || point.Lng > maxLng {
		return false
	}

	return true
}

func NewPolygon(points []Point) (Polygon, error) {
	if len(points) < 3 {
		return Polygon{}, ErrInsufficientPoints
	}

	normalized := make([]Point, 0, len(points))
	for _, point := range points {
		if !IsValidPoint(point) {
			return Polygon{}, ErrInvalidPoint
		}
		normalized = append(normalized, point)
	}

	if almostEqualPoint(normalized[0], normalized[len(normalized)-1]) {
		normalized = normalized[:len(normalized)-1]
	}

	if len(normalized) < 3 {
		return Polygon{}, ErrInsufficientPoints
	}

	bbox := buildBounds(normalized)
	if almostEqualFloat64(bbox.minLat, bbox.maxLat) || almostEqualFloat64(bbox.minLng, bbox.maxLng) {
		return Polygon{}, ErrInvalidPolygon
	}

	return Polygon{points: normalized, bbox: bbox}, nil
}

func (polygon Polygon) Points() []Point {
	points := make([]Point, len(polygon.points))
	copy(points, polygon.points)
	return points
}

func (polygon Polygon) Contains(point Point) bool {
	if !IsValidPoint(point) || len(polygon.points) < 3 {
		return false
	}

	if point.Lat < polygon.bbox.minLat || point.Lat > polygon.bbox.maxLat || point.Lng < polygon.bbox.minLng || point.Lng > polygon.bbox.maxLng {
		return false
	}

	inside := false
	lastIndex := len(polygon.points) - 1

	for currentIndex := 0; currentIndex < len(polygon.points); currentIndex++ {
		current := polygon.points[currentIndex]
		last := polygon.points[lastIndex]

		if isPointOnSegment(point, last, current) {
			return true
		}

		intersects := ((current.Lat > point.Lat) != (last.Lat > point.Lat)) &&
			(point.Lng < (last.Lng-current.Lng)*(point.Lat-current.Lat)/(last.Lat-current.Lat)+current.Lng)
		if intersects {
			inside = !inside
		}

		lastIndex = currentIndex
	}

	return inside
}

func HaversineDistanceKM(start Point, end Point) float64 {
	deltaLat := degreesToRadians(end.Lat - start.Lat)
	deltaLng := degreesToRadians(end.Lng - start.Lng)
	rLat1 := degreesToRadians(start.Lat)
	rLat2 := degreesToRadians(end.Lat)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) + math.Cos(rLat1)*math.Cos(rLat2)*math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKM * c
}

func buildBounds(points []Point) bounds {
	bbox := bounds{
		minLat: points[0].Lat,
		maxLat: points[0].Lat,
		minLng: points[0].Lng,
		maxLng: points[0].Lng,
	}

	for _, point := range points[1:] {
		if point.Lat < bbox.minLat {
			bbox.minLat = point.Lat
		}
		if point.Lat > bbox.maxLat {
			bbox.maxLat = point.Lat
		}
		if point.Lng < bbox.minLng {
			bbox.minLng = point.Lng
		}
		if point.Lng > bbox.maxLng {
			bbox.maxLng = point.Lng
		}
	}

	return bbox
}

func isPointOnSegment(point Point, start Point, end Point) bool {
	if point.Lat < math.Min(start.Lat, end.Lat)-epsilon || point.Lat > math.Max(start.Lat, end.Lat)+epsilon {
		return false
	}
	if point.Lng < math.Min(start.Lng, end.Lng)-epsilon || point.Lng > math.Max(start.Lng, end.Lng)+epsilon {
		return false
	}

	deltaLat := end.Lat - start.Lat
	deltaLng := end.Lng - start.Lng
	cross := (point.Lat-start.Lat)*deltaLng - (point.Lng-start.Lng)*deltaLat
	return math.Abs(cross) <= epsilon
}

func almostEqualPoint(first Point, second Point) bool {
	return almostEqualFloat64(first.Lat, second.Lat) && almostEqualFloat64(first.Lng, second.Lng)
}

func almostEqualFloat64(first float64, second float64) bool {
	return math.Abs(first-second) <= epsilon
}

func degreesToRadians(value float64) float64 {
	return value * math.Pi / 180
}
