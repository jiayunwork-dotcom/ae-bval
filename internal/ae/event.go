// Package ae 提供声发射（Acoustic Emission）事件数据与幅度统计。
// 一个事件是传感器采集到的一次瞬态波形，其峰值幅度以 dB 计量。
// 包内定义事件模型、幅度刻度换算与基本统计量，供上层拟合使用。
package ae

import (
	"errors"
	"fmt"
)

// Event 表示一次声发射事件。
//
// AmplitudeDB 是峰值幅度，单位 dB。材料声发射研究中习惯以
// dB 记录幅度，能量谱跨越数十 dB，直接做线性平均没有意义，
// 因此统计层一律先在幅度域工作，需要时再换算为当量震级。
type Event struct {
	// AmplitudeDB 峰值幅度，单位 dB（相对 1 微伏参考）。
	AmplitudeDB float64

	// SourceID 是可选的来源标识，便于追溯事件属于哪个试件或通道。
	SourceID string

	// TimeMS 是可选的相对到达时刻（毫秒），仅用于排序与展示。
	TimeMS float64
}

// NewEvent 构造一个事件。幅度必须是有限数，NaN 或 Inf 会被拒绝。
func NewEvent(amplitudeDB float64) (Event, error) {
	if !finite(amplitudeDB) {
		return Event{}, fmt.Errorf("ae: 幅度 %v 不是有限数", amplitudeDB)
	}
	return Event{AmplitudeDB: amplitudeDB}, nil
}

// MustEvent 与 NewEvent 相同，但参数不合法时直接 panic。
// 仅在构造常量样例数据时使用，生产路径请使用 NewEvent。
func MustEvent(amplitudeDB float64) Event {
	ev, err := NewEvent(amplitudeDB)
	if err != nil {
		panic(err)
	}
	return ev
}

// EventSet 是一组事件，表示一次试验记录到的全部声发射。
//
// 事件顺序与输入顺序一致；需要按幅度排序时使用 SortByAmplitude，
// 它会返回排序后的副本，不会修改原集合。
type EventSet struct {
	// Events 是原始事件切片，保持输入顺序。
	Events []Event

	// Label 是集合名称，例如试件号或试验编号。
	Label string
}

// NewEventSet 从事件切片构造集合。切片会被拷贝，调用方可以继续复用原切片。
func NewEventSet(label string, events []Event) *EventSet {
	cp := make([]Event, len(events))
	copy(cp, events)
	return &EventSet{Events: cp, Label: label}
}

// NewEventSetFromAmplitudes 从幅度切片快速构造集合，事件源与时刻留空。
func NewEventSetFromAmplitudes(label string, amplitudesDB []float64) (*EventSet, error) {
	events := make([]Event, 0, len(amplitudesDB))
	for _, a := range amplitudesDB {
		ev, err := NewEvent(a)
		if err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return NewEventSet(label, events), nil
}

// Len 返回事件数。
func (s *EventSet) Len() int {
	if s == nil {
		return 0
	}
	return len(s.Events)
}

// Amplitudes 返回所有事件幅度的副本切片。
func (s *EventSet) Amplitudes() []float64 {
	out := make([]float64, s.Len())
	for i, e := range s.Events {
		out[i] = e.AmplitudeDB
	}
	return out
}

// Clone 返回深度副本，后续修改不会影响原集合。
func (s *EventSet) Clone() *EventSet {
	return NewEventSet(s.Label, s.Events)
}

// SortByAmplitude 返回按幅度升序排列的副本。
func (s *EventSet) SortByAmplitude() *EventSet {
	out := s.Clone()
	sortAscending(out.Events)
	return out
}

// SubsetLargerThan 返回幅度严格大于阈值的事件子集，不改变原集合。
func (s *EventSet) SubsetLargerThan(thresholdDB float64) *EventSet {
	var picked []Event
	for _, e := range s.Events {
		if e.AmplitudeDB > thresholdDB {
			picked = append(picked, e)
		}
	}
	return NewEventSet(s.Label+">"+formatThreshold(thresholdDB), picked)
}

// Append 追加一批事件并返回新集合。原始集合不变。
func (s *EventSet) Append(other *EventSet) *EventSet {
	all := make([]Event, 0, s.Len()+other.Len())
	all = append(all, s.Events...)
	all = append(all, other.Events...)
	return NewEventSet(s.Label+"+"+other.Label, all)
}

// ErrNoEvents 表示集合为空。
var ErrNoEvents = errors.New("ae: 事件表为空，没有可统计的幅度")

// finite 判断浮点数是否为有限值。
func finite(v float64) bool {
	return !isNaN(v) && !isInf(v)
}
