package report

import (
	"fmt"
	"math"
	"strings"
)

// FormatNumber prints a float with enough digits for enzyme work.
func FormatNumber(v float64) string {
	if math.Abs(v) >= 1e5 || (math.Abs(v) < 1e-4 && v != 0) {
		return fmt.Sprintf("%.6e", v)
	}
	return fmt.Sprintf("%.8g", v)
}

// FormatCompact trims trailing zeros.
func FormatCompact(v float64) string {
	s := fmt.Sprintf("%.6g", v)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

// FormatPercent prints a percentage with one decimal.
func FormatPercent(v float64) string {
	return fmt.Sprintf("%.1f%%", v)
}

// FormatRatio prints a dimensionless ratio.
func FormatRatio(v float64) string {
	return fmt.Sprintf("%.4g", v)
}

// FormatConcentration prints a concentration in mM.
func FormatConcentration(v float64) string {
	return FormatNumber(v) + " mM"
}

// FormatRate prints a rate with the Vmax unit convention.
func FormatRate(v float64) string {
	return FormatNumber(v)
}

// PadRight right-pads a label.
func PadRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
