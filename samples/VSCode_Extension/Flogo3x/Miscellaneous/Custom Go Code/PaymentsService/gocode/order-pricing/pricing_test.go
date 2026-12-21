package orderpricing

import (
	"math"
	"testing"
)

func TestApplyDiscount(t *testing.T) {
	cases := []struct {
		amount  float64
		coupon  string
		want    float64
		wantPct int
		wantErr bool
	}{
		{120, "SAVE10", 108, 10, false},
		{99.99, "welcome15", 84.99, 15, false},
		{50, "", 50, 0, false},
		{50, "BOGUS", 0, 0, true},
		{-1, "SAVE10", 0, 0, true},
		{1e308, "SAVE10", 0, 0, true},
		{math.NaN(), "", 0, 0, true},
	}
	for _, c := range cases {
		got, pct, err := ApplyDiscount(c.amount, c.coupon)
		if (err != nil) != c.wantErr || got != c.want || pct != c.wantPct {
			t.Errorf("ApplyDiscount(%v, %q) = %v, %v, %v", c.amount, c.coupon, got, pct, err)
		}
	}
}
