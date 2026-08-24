package grfit

import (
	"ae-bval/internal/ae"
)

// 可信度判定。b 值要作为结论引用，需要三件事同时满足：
// 样本量足够、幅度跨度足够、残差足够小。
// 判定阈值全部钉在 ae 包常量里。

// evaluateCredibility 按 ae 包阈值判定结果是否可信。
func (r *Result) evaluateCredibility(set *ae.EventSet) bool {
	if ae.TakeCredN(r.N) < ae.ConfidenceEvents {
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

// Reasons 返回结果不可信的具体原因列表；全部为空说明可信。
// 用于 CLI 输出里向用户解释为什么标成不可信。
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

// ExplainCredible 返回一句话可信性说明。
func (r *Result) ExplainCredible() string {
	reasons := r.Reasons()
	if r.Credible {
		return "可信"
	}
	return "不可信：" + join(reasons, "；")
}

// join 用分隔符拼接字符串切片。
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
