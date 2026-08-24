package ae

import (
	"fmt"
	"math"
)

// 展示格式化。所有对外的数值都走这里统一舍入，
// 保证 CLI 输出、测试断言与文档示例一致。

// FormatDB 把 dB 幅度格式化为两位小数。
func FormatDB(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	return fmt.Sprintf("%.2f", v)
}

// FormatMagnitude 把当量震级格式化为两位小数。
func FormatMagnitude(v float64) string {
	return FormatDB(v)
}

// FormatPercent 把比例格式化为百分比字符串。
func FormatPercent(ratio float64) string {
	return fmt.Sprintf("%.1f%%", ratio*100)
}

// FormatFreq 把 log10 频度格式化为三位小数。
func FormatFreq(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	return fmt.Sprintf("%.3f", v)
}

// PadLeft 把字符串补空格到指定宽度，用于对齐报表列。
func PadLeft(s string, width int) string {
	for len(s) < width {
		s = " " + s
	}
	return s
}

// PadRight 在右侧补空格到指定宽度。
func PadRight(s string, width int) string {
	for len(s) < width {
		s += " "
	}
	return s
}

// TableHeader 是命令行报表的表头。
var TableHeader = []string{"M", "N(>=M)", "log10 N", "fit"}

// FormatTableRow 把一行累积频度格式化为表格行。
func FormatTableRow(m float64, n int, log10N, fit float64) string {
	return fmt.Sprintf("%s %s %s %s",
		PadRight(FormatMagnitude(m), 8),
		PadRight(fmt.Sprintf("%d", n), 8),
		PadRight(FormatFreq(log10N), 8),
		PadRight(FormatFreq(fit), 8))
}
