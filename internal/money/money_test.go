package money

import (
	"errors"
	"testing"
)

func TestParseEURCents_ValidExamples(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		amount string
		want   int64
	}{
		{name: "integer", amount: "1", want: 100},
		{name: "one_cent", amount: "0.01", want: 1},
		{name: "ten_cents", amount: "0.10", want: 10},
		{name: "single_decimal_zero", amount: "1.0", want: 100},
		{name: "two_decimal_zeros", amount: "1.00", want: 100},
		{name: "single_decimal", amount: "14.5", want: 1450},
		{name: "two_decimals", amount: "14.50", want: 1450},
		{name: "large_integer", amount: "61238", want: 6123800},
		{name: "large_decimal", amount: "62251.50", want: 6225150},
		{name: "max_supported_cents", amount: "92233720368547758.07", want: maxInt64},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseEURCents(tc.amount)
			if err != nil {
				t.Fatalf("ParseEURCents(%q) returned error: %v", tc.amount, err)
			}
			if got != tc.want {
				t.Fatalf("ParseEURCents(%q)=%d, want %d", tc.amount, got, tc.want)
			}
		})
	}
}

func TestParseEURCents_DecimalPadding(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		first  string
		second string
		want   int64
	}{
		{name: "one_euro", first: "1.0", second: "1.00", want: 100},
		{name: "fourteen_and_half", first: "14.5", second: "14.50", want: 1450},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			first, err := ParseEURCents(tc.first)
			if err != nil {
				t.Fatalf("ParseEURCents(%q) returned error: %v", tc.first, err)
			}
			second, err := ParseEURCents(tc.second)
			if err != nil {
				t.Fatalf("ParseEURCents(%q) returned error: %v", tc.second, err)
			}
			if first != tc.want || second != tc.want {
				t.Fatalf("expected %q and %q to both parse as %d, got %d and %d", tc.first, tc.second, tc.want, first, second)
			}
		})
	}
}

func TestParseEURCents_InvalidExamples(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		amount string
	}{
		{name: "empty", amount: ""},
		{name: "single_space", amount: " "},
		{name: "trailing_dot", amount: "1."},
		{name: "leading_dot", amount: ".50"},
		{name: "comma_separator", amount: "1,23"},
		{name: "space_separator", amount: "1 000"},
		{name: "scientific_notation", amount: "1e2"},
		{name: "letters", amount: "abc"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertParseErrorIs(t, tc.amount, ErrInvalidAmountFormat)
		})
	}
}

func TestParseEURCents_MoreThanTwoDecimalsRejected(t *testing.T) {
	t.Parallel()

	tests := []string{"1.234", "12.345", "0.001"}
	for _, amount := range tests {
		amount := amount
		t.Run(amount, func(t *testing.T) {
			t.Parallel()
			assertParseErrorIs(t, amount, ErrInvalidAmountFormat)
		})
	}
}

func TestParseEURCents_ZeroRejected(t *testing.T) {
	t.Parallel()

	tests := []string{"0", "0.00", "000", "000.00"}
	for _, amount := range tests {
		amount := amount
		t.Run(amount, func(t *testing.T) {
			t.Parallel()
			assertParseErrorIs(t, amount, ErrAmountNotPositive)
		})
	}
}

func TestParseEURCents_NegativeAndSignedRejected(t *testing.T) {
	t.Parallel()

	tests := []string{"-1", "+1", "-0.01", "+0.01"}
	for _, amount := range tests {
		amount := amount
		t.Run(amount, func(t *testing.T) {
			t.Parallel()
			assertParseErrorIs(t, amount, ErrInvalidAmountFormat)
		})
	}
}

func TestParseEURCents_WhitespaceRejected(t *testing.T) {
	t.Parallel()

	tests := []string{" 1.00 ", "1.00 ", "\t1.00", "1.00\n", "\n1.00"}
	for _, amount := range tests {
		amount := amount
		t.Run(amount, func(t *testing.T) {
			t.Parallel()
			assertParseErrorIs(t, amount, ErrInvalidAmountFormat)
		})
	}
}

func TestParseEURCents_OverflowRejected(t *testing.T) {
	t.Parallel()

	tests := []string{
		"92233720368547758.08", // max is ...58.07
		"9223372036854775808",  // overflows during euro parsing
	}
	for _, amount := range tests {
		amount := amount
		t.Run(amount, func(t *testing.T) {
			t.Parallel()
			assertParseErrorIs(t, amount, ErrAmountOverflow)
		})
	}
}

func TestSumCents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		amounts []int64
		want    int64
	}{
		{name: "empty", amounts: nil, want: 0},
		{name: "single", amounts: []int64{100}, want: 100},
		{name: "multiple", amounts: []int64{100, 1450, 6225150}, want: 6226700},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := SumCents(tc.amounts)
			if err != nil {
				t.Fatalf("SumCents(%v) returned error: %v", tc.amounts, err)
			}
			if got != tc.want {
				t.Fatalf("SumCents(%v)=%d, want %d", tc.amounts, got, tc.want)
			}
		})
	}
}

func TestSumCents_OverflowRejected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		amounts []int64
	}{
		{name: "positive_overflow", amounts: []int64{maxInt64, 1}},
		{name: "negative_overflow", amounts: []int64{-maxInt64 - 1, -1}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := SumCents(tc.amounts)
			if !errors.Is(err, ErrSumOverflow) {
				t.Fatalf("SumCents(%v) error=%v, want errors.Is(..., ErrSumOverflow)", tc.amounts, err)
			}
		})
	}
}

func assertParseErrorIs(t *testing.T, amount string, want error) {
	t.Helper()

	_, err := ParseEURCents(amount)
	if err == nil {
		t.Fatalf("ParseEURCents(%q) expected error, got nil", amount)
	}
	if !errors.Is(err, want) {
		t.Fatalf("ParseEURCents(%q) error=%v, want errors.Is(..., %v)", amount, err, want)
	}
}
