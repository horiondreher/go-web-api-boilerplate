package geo

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_NewPolygon_Validation(t *testing.T) {
	_, err := NewPolygon([]Point{{Lat: 24.9, Lng: 67.1}, {Lat: 24.8, Lng: 67.2}})
	require.ErrorIs(t, err, ErrInsufficientPoints)

	_, err = NewPolygon([]Point{{Lat: 91, Lng: 67.1}, {Lat: 24.9, Lng: 67.2}, {Lat: 24.8, Lng: 67.3}})
	require.ErrorIs(t, err, ErrInvalidPoint)

	_, err = NewPolygon([]Point{{Lat: 24.9, Lng: 67.1}, {Lat: 24.9, Lng: 67.2}, {Lat: 24.9, Lng: 67.3}})
	require.ErrorIs(t, err, ErrInvalidPolygon)
}

func Test_NewPolygon_AcceptsClosedRingInput(t *testing.T) {
	polygon, err := NewPolygon([]Point{
		{Lat: 24.9209, Lng: 67.1312},
		{Lat: 24.9209, Lng: 67.1380},
		{Lat: 24.9150, Lng: 67.1380},
		{Lat: 24.9150, Lng: 67.1312},
		{Lat: 24.9209, Lng: 67.1312},
	})
	require.NoError(t, err)
	require.Len(t, polygon.Points(), 4)
}

func Test_Polygon_Contains(t *testing.T) {
	polygon, err := NewPolygon([]Point{
		{Lat: 24.9209, Lng: 67.1312},
		{Lat: 24.9209, Lng: 67.1380},
		{Lat: 24.9150, Lng: 67.1380},
		{Lat: 24.9150, Lng: 67.1312},
	})
	require.NoError(t, err)

	require.True(t, polygon.Contains(Point{Lat: 24.9180, Lng: 67.1340}))
	require.False(t, polygon.Contains(Point{Lat: 24.9300, Lng: 67.1340}))
	require.False(t, polygon.Contains(Point{Lat: 24.9180, Lng: 67.1500}))
	require.True(t, polygon.Contains(Point{Lat: 24.9209, Lng: 67.1350}))
	require.True(t, polygon.Contains(Point{Lat: 24.9209, Lng: 67.1312}))
}

func Test_HaversineDistanceKM(t *testing.T) {
	start := Point{Lat: 24.8607, Lng: 67.0011}
	end := Point{Lat: 24.9209, Lng: 67.1312}

	distance := HaversineDistanceKM(start, end)
	require.Greater(t, distance, 10.0)
	require.Less(t, distance, 20.0)
	require.InDelta(t, 0.0, HaversineDistanceKM(start, start), 1e-9)

	require.False(t, math.IsNaN(distance))
	require.False(t, math.IsInf(distance, 0))
}
