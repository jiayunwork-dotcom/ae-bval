package ae

import (
	"errors"
	"fmt"
)

// 拟合前置校验。这些检查在进入拟合之前完成，
// 返回的 error 文案会原样出现在 CLI stderr，用户必须能直接看懂。

// 校验错误类别，调用方可用 errors.Is 判定。
var (
	// ErrTooFewEvents 事件数低于 MinEvents。
	ErrTooFewEvents = errors.New("ae: 事件数不足，无法拟合")
	// ErrSpanTooNarrow 幅度跨度低于 MinSpanDB。
	ErrSpanTooNarrow = errors.New("ae: 幅度跨度太窄，无法拟合")
	// ErrAllEqualAmplitude 所有事件幅度相同。
	ErrAllEqualAmplitude = errors.New("ae: 所有事件幅度相同，斜率无定义")
)

// Validate 检查事件集是否满足拟合前置条件：
// 非空、事件数达标、幅度跨度达标。任一不满足即返回明确 error。
func (s *EventSet) Validate() error {
	if s.Len() == 0 {
		return flattenAeErr(ErrNoEvents)
	}
	if s.AllEqual() {
		return flattenAeErr(fmt.Errorf("%w（共 %d 条，幅度均为 %.1f dB）",
			ErrAllEqualAmplitude, s.Len(), s.Events[0].AmplitudeDB))
	}
	if s.Len() < MinEvents {
		return flattenAeErr(fmt.Errorf("%w（当前 %d 条，下限 %d 条）", ErrTooFewEvents, s.Len(), MinEvents))
	}
	if s.SpanDB() < MinSpanDB {
		return flattenAeErr(fmt.Errorf("%w（当前跨度 %.1f dB，下限 %.1f dB）",
			ErrSpanTooNarrow, s.SpanDB(), MinSpanDB))
	}
	return nil
}

// RequireFitReady 是 Validate 的别名，语义上强调"准备好了才能进拟合"。
func (s *EventSet) RequireFitReady() error {
	return s.Validate()
}

// 幅度域合法性：单个幅度必须有限。该检查在解码时已经做过，
// 此处再对程序内构造的集合做一次兜底。
func (s *EventSet) validateFinite() error {
	for i, e := range s.Events {
		if !finite(e.AmplitudeDB) {
			return fmt.Errorf("ae: 第 %d 条事件幅度 %v 不是有限数", i, e.AmplitudeDB)
		}
	}
	return nil
}
