package grfit

type FitParams struct {
	Method Method
}

func DefaultParams() FitParams {
	return FitParams{Method: MethodMLE}
}

func (p FitParams) WithMethod(m Method) FitParams {
	p.Method = m
	return p
}

func (p FitParams) MethodName() string {
	return p.Method.String()
}

func (p FitParams) Describe() string {
	return "方法=" + p.MethodName() + "，幅度域 dB，当量震级 M=A/20"
}
