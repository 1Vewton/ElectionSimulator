package mathematics

import (
	"testing"
)

// TestLimiter tests functions related to limiter
func TestLimiter(t *testing.T) {
	t.Parallel()
	testLimiter := NewLimiter(
		1.0,
		-1.0,
	)
	testData1 := testLimiter.Bind(0.1)
	if testData1 != 0.1 {
		t.Fatalf(
			"expected %f, got %f",
			0.1,
			testData1,
		)
	}
	testData2 := testLimiter.Bind(-1.0)
	if testData2 != -1.0 {
		t.Fatalf(
			"expected %f, got %f",
			-1.0,
			testData2,
		)
	}
	testData3 := testLimiter.Bind(1.0)
	if testData3 != 1.0 {
		t.Fatalf(
			"expected %f, got %f",
			1.0,
			testData3,
		)
	}
	testData4 := testLimiter.Bind(10.0)
	if testData4 != 1.0 {
		t.Fatalf(
			"expected %f, got %f",
			1.0,
			testData4,
		)
	}
	testData5 := testLimiter.Bind(-10.0)
	if testData5 != -1.0 {
		t.Fatalf(
			"expected %f, got %f",
			-1.0,
			testData5,
		)
	}
}
