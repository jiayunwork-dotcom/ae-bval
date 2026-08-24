package grfit

import (
	"errors"
	"fmt"
	"math"
)

// 拟合结果合法性校验。
//
// b 值必须严格大于 0：Gutenberg–Richter 关系要求小事件多于
// 大事件，斜率必然为正。b 小于等于 0 说明数据形态异常
// （例如大事件反而更多），此时拒绝输出。

var (
	// ErrNonPositiveB b 值非正。
	ErrNonPositiveB = errors.New("grfit: b 值必须为正，当前数据形态异常")
	// errDegenerateB 拟合退化（分母为零）。
	errDegenerateB = errors.New("grfit: 拟合退化：震级差为零")
	// errNotEnoughPoints 参与回归的点不足。
	errNotEnoughPoints = errors.New("grfit: 参与回归的点不足")
)

// validateB 检查 b 值是否合法。b 必须有限且大于 0。
func validateB(b float64) error {
	if !finite(b) {
		return fmt.Errorf("grfit: b 值 %v 不是有限数", b)
	}
	if b <= 0 {
		return fmt.Errorf("%w（b=%.4f）", ErrNonPositiveB, b)
	}
	return nil
}

// ValidateResult 校验结果对象完整性，供外部调用与对照实现使用。
// 需要给出可信结论前，结果必须通过此校验。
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

// finite 判断浮点数有限。
func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
