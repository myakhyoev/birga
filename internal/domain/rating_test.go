package domain

import (
	"math"
	"testing"
)

func TestValidRating(t *testing.T) {
	for _, r := range []float64{1, 1.5, 2, 2.5, 3, 3.5, 4, 4.5, 5} {
		if !ValidRating(r) {
			t.Errorf("%v should be valid", r)
		}
	}

	for _, r := range []float64{-1, 0, 0.5, 1.2, 4.75, 5.5, 1e300, math.NaN(), math.Inf(1)} {
		if ValidRating(r) {
			t.Errorf("%v should be invalid", r)
		}
	}
}
