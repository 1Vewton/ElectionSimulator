package politics

// Ideology defines the axis for ideology
type Ideology struct {
	Politics  float64
	Economics float64
}

// NewIdeology creates new ideology
func NewIdeology(
	politicsVal float64,
	economicsVal float64,
) *Ideology {
	return &Ideology{}
}
