package grfit

// FitParams 控制拟合过程。当前只有方法选择；
// 阈值类常量统一引用 ae 包，避免两处漂移。
type FitParams struct {
	// Method 选择拟合算法，默认是 MethodMLE。
	Method Method
}

// DefaultParams 返回默认拟合参数。
func DefaultParams() FitParams {
	return FitParams{Method: MethodMLE}
}

// WithMethod 返回把方法设为 m 的新参数。
func (p FitParams) WithMethod(m Method) FitParams {
	p.Method = m
	return p
}

// MethodName 返回方法展示名。
func (p FitParams) MethodName() string {
	return p.Method.String()
}

// Describe 返回拟合设置的一段描述文本。
func (p FitParams) Describe() string {
	return "方法=" + p.MethodName() + "，幅度域 dB，当量震级 M=A/20"
}
