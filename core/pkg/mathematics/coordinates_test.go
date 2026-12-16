package mathematics

import (
	"math"
	"testing"
)

// TestEuclideanDistance tests the euclidean distance
func TestEuclideanDistance(t *testing.T) {
	t.Parallel()
	coordinateForTest1 := &BasicCoordinate{
		X: 1.0,
		Y: 1.0,
	}
	coordinateForTest2 := &BasicCoordinate{
		X: 1.0,
		Y: 1.0,
	}
	expectedDistance1 := 0.0
	euclideanDistanceMeasured := EuclideanDistance(
		coordinateForTest1,
		coordinateForTest2,
	)
	if euclideanDistanceMeasured != expectedDistance1 {
		t.Fatalf(
			"expected distance to be %f, got %f",
			euclideanDistanceMeasured,
			expectedDistance1,
		)
	}
	coordinateForTest3 := &BasicCoordinate{
		X: -1.0,
		Y: -1.0,
	}
	expectedDistance3 := math.Sqrt(8.0)
	euclideanDistanceMeasured3 := EuclideanDistance(
		coordinateForTest1,
		coordinateForTest3,
	)
	if expectedDistance3 != euclideanDistanceMeasured3 {
		t.Fatalf(
			"expected %f, got %f",
			expectedDistance3,
			euclideanDistanceMeasured3,
		)
	}
}
