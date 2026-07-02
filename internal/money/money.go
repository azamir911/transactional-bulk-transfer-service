package money

import (
	"errors"
	"fmt"
)

const maxInt64 = int64(^uint64(0) >> 1)

var (
	// ErrInvalidAmountFormat means the amount does not match the accepted EUR format.
	ErrInvalidAmountFormat = errors.New("money: invalid amount format")
	// ErrAmountNotPositive means the parsed amount is zero or negative.
	ErrAmountNotPositive = errors.New("money: amount must be greater than zero")
	// ErrAmountOverflow means parsed cents cannot fit in int64.
	ErrAmountOverflow = errors.New("money: amount overflows int64 cents")
	// ErrSumOverflow means a sum of cents cannot fit in int64.
	ErrSumOverflow = errors.New("money: sum overflows int64")
)

// ParseEURCents converts a strictly formatted EUR amount string into integer cents.
func ParseEURCents(amount string) (int64, error) {
	if amount == "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
	}

	var euros int64
	var cents int64
	var hasDot bool
	var decimals int
	var seenWholeDigits bool

	for i := 0; i < len(amount); i++ {
		ch := amount[i]

		if ch >= '0' && ch <= '9' {
			digit := int64(ch - '0')
			if !hasDot {
				seenWholeDigits = true
				if euros > (maxInt64-digit)/10 {
					return 0, fmt.Errorf("%w: %q", ErrAmountOverflow, amount)
				}
				euros = euros*10 + digit
				continue
			}

			if decimals >= 2 {
				return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
			}
			cents = cents*10 + digit
			decimals++
			continue
		}

		if ch == '.' {
			if hasDot || !seenWholeDigits {
				return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
			}
			hasDot = true
			continue
		}

		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
	}

	if !seenWholeDigits {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
	}
	if hasDot && decimals == 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
	}
	if hasDot && decimals == 1 {
		cents *= 10
	}

	if euros == 0 && cents == 0 {
		return 0, fmt.Errorf("%w: %q", ErrAmountNotPositive, amount)
	}
	if euros > (maxInt64-cents)/100 {
		return 0, fmt.Errorf("%w: %q", ErrAmountOverflow, amount)
	}

	return euros*100 + cents, nil
}

// SumCents sums cents values and detects int64 overflow.
func SumCents(amounts []int64) (int64, error) {
	var total int64
	for _, amount := range amounts {
		next := total + amount
		if (amount > 0 && next < total) || (amount < 0 && next > total) {
			return 0, fmt.Errorf("%w: current=%d add=%d", ErrSumOverflow, total, amount)
		}
		total = next
	}
	return total, nil
}
