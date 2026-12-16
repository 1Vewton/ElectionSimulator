package mathematics

import (
	"math"
)

// BasicCoordinate defines the basic coordinate
type BasicCoordinate struct {
	X float64
	Y float64
}

// GetX gets the x axis
func (coordinate *BasicCoordinate) GetX() float64 {
	return coordinate.X
}

// GetY gets the y axis
func (coordinate *BasicCoordinate) GetY() float64 {
	return coordinate.Y
}

// Coordinate defines the interface for coordinate
type Coordinate interface {
	GetX() float64
	GetY() float64
}

// EuclideanDistance gets the euclidean distance
func EuclideanDistance(
	point1 Coordinate,
	point2 Coordinate,
) float64 {
	x1 := point1.GetX()
	x2 := point2.GetX()
	y1 := point1.GetY()
	y2 := point2.GetY()
	return math.Sqrt(
		((x2 - x1) * (x2 - x1)) + ((y2 - y1) * (y2 - y1)),
	)
}
