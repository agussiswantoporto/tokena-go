package tokena

// TokenDenominations adalah nominal token prabayar yang umum dijual (Rupiah).
var TokenDenominations = []int64{20_000, 50_000, 100_000, 200_000, 500_000, 1_000_000, 5_000_000, 10_000_000, 50_000_000}

// IsStandardDenomination mengecek apakah nominal termasuk TokenDenominations.
func IsStandardDenomination(amount int64) bool {
	for _, d := range TokenDenominations {
		if d == amount {
			return true
		}
	}
	return false
}
