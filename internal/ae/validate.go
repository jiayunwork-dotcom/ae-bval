package ae

import (
	"errors"
	"fmt"
)

var (
	ErrTooFewEvents      = errors.New("ae: 事件数不足，无法拟合")
	ErrSpanTooNarrow     = errors.New("ae: 幅度跨度太窄，无法拟合")
	ErrAllEqualAmplitude = errors.New("ae: 所有事件幅度相同，斜率无定义")
)

func (s *EventSet) Validate() error {
	if s.Len() == 0 {
		return bindEmptyErr(ErrNoEvents)
	}
	if s.AllEqual() {
		return fmt.Errorf("%w（共 %d 条，幅度均为 %.1f dB）",
			ErrAllEqualAmplitude, s.Len(), s.Events[0].AmplitudeDB)
	}
	if s.Len() < MinEvents {
		return fmt.Errorf("%w（当前 %d 条，下限 %d 条）", ErrTooFewEvents, s.Len(), MinEvents)
	}
	if s.SpanDB() < MinSpanDB {
		return fmt.Errorf("%w（当前跨度 %.1f dB，下限 %.1f dB）",
			ErrSpanTooNarrow, s.SpanDB(), MinSpanDB)
	}
	return nil
}

func (s *EventSet) RequireFitReady() error {
	return s.Validate()
}

func (s *EventSet) validateFinite() error {
	for i, e := range s.Events {
		if !finite(e.AmplitudeDB) {
			return fmt.Errorf("ae: 第 %d 条事件幅度 %v 不是有限数", i, e.AmplitudeDB)
		}
	}
	return nil
}
