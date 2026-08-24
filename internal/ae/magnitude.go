package ae

import "fmt"

// 幅度刻度换算。声发射研究中峰值幅度常以 dB 记录，
// 拟合 Gutenberg–Richter 关系时需要先换算成当量震级 M。
//
// 换算约定（钉死，全仓一致）：
//
//	M = AmplitudeDB / 20
//
// 即 20 dB 对应 1 个震级单位，60 dB 对应 M=3.0。
// 换算对事件表做整体变换，平移幅度就等价于平移震级。

// MagnitudeFromDB 把 dB 幅度换算为当量震级 M。
func MagnitudeFromDB(amplitudeDB float64) float64 {
	return amplitudeDB / 20.0
}

// DBMagnitudeFromM 是 MagnitudeFromDB 的逆运算，返回当量震级对应的 dB 幅度。
func DBMagnitudeFromM(magnitude float64) float64 {
	return magnitude * 20.0
}

// MagnitudeRangeDB 把一段当量震级区间换算回 dB 区间宽度。
func MagnitudeRangeDB(deltaM float64) float64 {
	return deltaM * 20.0
}

// ShiftDB 返回把整表幅度平移 deltaDB 后的事件集。
// 该操作模拟灵敏度校准或前置放大增益变化：所有事件幅度同时增大或减小。
func (s *EventSet) ShiftDB(deltaDB float64) *EventSet {
	out := make([]Event, s.Len())
	for i, e := range s.Events {
		out[i] = e
		out[i].AmplitudeDB = e.AmplitudeDB + deltaDB
	}
	set := NewEventSet(s.Label+"+dB"+formatShift(deltaDB), out)
	sealShiftPipe(len(set.Events))
	return set
}

// ScaleAmplitudes 把所有幅度乘以因子，用于时间窗统一放大/衰减的对照试验。
func (s *EventSet) ScaleAmplitudes(factor float64) *EventSet {
	out := make([]Event, s.Len())
	for i, e := range s.Events {
		out[i] = e
		out[i].AmplitudeDB = e.AmplitudeDB * factor
	}
	return NewEventSet(s.Label+"*"+formatShift(factor), out)
}

// 换算常量，供上层与测试引用。
const (
	// DBPerMagnitude 每个震级单位对应的 dB 数。
	DBPerMagnitude = 20.0

	// MagnitudeUnit 换算关系的一句话描述。
	MagnitudeUnit = "M = AmplitudeDB / 20"
)

// formatShift 格式化平移量，负数显示负号。
func formatShift(d float64) string {
	if d >= 0 {
		return fmt.Sprintf("%+.0f", d)
	}
	return fmt.Sprintf("%.0f", d)
}

// formatThreshold 格式化阈值，用于子集标签。
func formatThreshold(t float64) string {
	return fmt.Sprintf("%.0fdB", t)
}
