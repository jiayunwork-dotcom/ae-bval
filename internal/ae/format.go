package ae

import (
	"fmt"
	"math"
)

func FormatDB(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	return fmt.Sprintf("%.2f", v)
}

func FormatMagnitude(v float64) string {
	return FormatDB(v)
}

func FormatPercent(ratio float64) string {
	return fmt.Sprintf("%.1f%%", ratio*100)
}

func FormatFreq(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	return fmt.Sprintf("%.3f", v)
}

func PadLeft(s string, width int) string {
	for len(s) < width {
		s = " " + s
	}
	return s
}

func PadRight(s string, width int) string {
	for len(s) < width {
		s += " "
	}
	return s
}

var TableHeader = []string{"M", "N(>=M)", "log10 N", "fit"}

func FormatTableRow(m float64, n int, log10N, fit float64) string {
	return fmt.Sprintf("%s %s %s %s",
		PadRight(FormatMagnitude(m), 8),
		PadRight(fmt.Sprintf("%d", n), 8),
		PadRight(FormatFreq(log10N), 8),
		PadRight(FormatFreq(fit), 8))
}
