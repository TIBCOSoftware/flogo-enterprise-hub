// Package orderpricing prices a checkout: it applies a coupon to an order amount.
package orderpricing

import (
	"fmt"
	"math"
	"strings"
)

// maxAmount is the largest order amount that checkout accepts.
const maxAmount = 1_000_000

// coupons maps each coupon code to its discount in percent.
var coupons = map[string]int{
	"SAVE10":    10,
	"WELCOME15": 15,
	"VIP25":     25,
}

// ApplyDiscount returns the amount to charge after the coupon's discount, rounded to cents.
// An empty coupon code gives no discount; an unknown code, or an amount below 0 or above maxAmount, is an error.
func ApplyDiscount(amount float64, couponCode string) (finalAmount float64, discountPercent int, err error) {
	if math.IsNaN(amount) || amount < 0 || amount > maxAmount {
		return 0, 0, fmt.Errorf("amount must be from 0 to %d, got %g", maxAmount, amount)
	}
	code := strings.ToUpper(strings.TrimSpace(couponCode))
	if code != "" {
		pct, ok := coupons[code]
		if !ok {
			return 0, 0, fmt.Errorf("coupon %q is not valid", couponCode)
		}
		discountPercent = pct
	}
	finalAmount = math.Round(amount*float64(100-discountPercent)) / 100
	return finalAmount, discountPercent, nil
}
