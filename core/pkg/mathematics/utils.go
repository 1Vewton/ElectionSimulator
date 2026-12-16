package mathematics

// Limiter defines the limiter for value to certain range
type Limiter struct {
	ceil  float64
	floor float64
}

// NewLimiter creates new limiter
func NewLimiter(
	ceil float64,
	floor float64,
) *Limiter {
	return &Limiter{
		ceil:  ceil,
		floor: floor,
	}
}

// Bind binds the value for limiter
func (limiter *Limiter) Bind(
	value float64,
) float64 {
	return max(min(value, limiter.ceil), limiter.floor)
}
