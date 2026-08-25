package grfit

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrNonPositiveB    = errors.New("grfit: b 值必须为正，当前数据形态异常")
	errDegenerateB     = errors.New("grfit: 拟合退化：震级差为零")
	errNotEnoughPoints = errors.New("grfit: 参与回归的点不足")
)

func validateB(b float64) error {
	if !finite(b) {
		return fmt.Errorf("grfit: b 值 %v 不是有限数", b)
	}
	if b <= 0 {
		return fmt.Errorf("%w（b=%.4f）", ErrNonPositiveB, b)
	}
	return nil
}

func ValidateResult(r *Result) error {
	if r == nil {
		return errors.New("grfit: 结果为空")
	}
	if err := validateB(r.B); err != nil {
		return err
	}
	if !finite(r.A) {
		return errors.New("grfit: 截距 a 不是有限数")
	}
	if r.N <= 0 {
		return errors.New("grfit: 事件数必须为正")
	}
	return nil
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
