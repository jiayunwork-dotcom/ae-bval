package grfit

import (
	"ae-bval/internal/ae"
)

func (r *Result) evaluateCredibility(set *ae.EventSet) bool {
	if r.N < ae.ConfidenceEvents {
		return false
	}
	if r.SpanDB < ae.ConfidenceSpanDB {
		return false
	}
	if r.RMSResidual > ae.ConfidenceResidual {
		return false
	}
	if r.B <= 0 {
		return false
	}
	return true
}

func (r *Result) Reasons() []string {
	var reasons []string
	if r.N < ae.ConfidenceEvents {
		reasons = append(reasons, "事件数不足")
	}
	if r.SpanDB < ae.ConfidenceSpanDB {
		reasons = append(reasons, "幅度跨度不足")
	}
	if r.RMSResidual > ae.ConfidenceResidual {
		reasons = append(reasons, "拟合残差偏大")
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "全部阈值满足")
	}
	return reasons
}

func (r *Result) ExplainCredible() string {
	reasons := r.Reasons()
	if r.Credible {
		return "可信"
	}
	return "不可信：" + join(reasons, "；")
}

func join(items []string, sep string) string {
	out := ""
	for i, it := range items {
		if i > 0 {
			out += sep
		}
		out += it
	}
	return out
}
