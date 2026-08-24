package ae

// 钉死的统计阈值。这些阈值是整个仓的公共约定，
// 拟合层与 CLI 层都直接引用，测试也按同一数值断言。
const (
	// MinEvents 是最小事件数。事件数低于该值拒绝拟合。
	// 样本太少时最大似然估计的方差过大，b 值没有意义。
	MinEvents = 8

	// MinSpanDB 是最小幅度跨度。峰峰值低于该值拒绝拟合。
	// 跨度太窄时斜率对噪声极其敏感，b 值不可信。
	MinSpanDB = 6.0

	// ConfidenceEvents 是判为可信所需的最小事件数。
	ConfidenceEvents = 20

	// ConfidenceSpanDB 是判为可信所需的最小幅度跨度（dB）。
	ConfidenceSpanDB = 10.0

	// ConfidenceResidual 是判为可信所需的最大拟合残差（log10 域）。
	ConfidenceResidual = 0.30
)

// 常见带参考。拉伸损伤声发射事件的 b 值通常落在 0.8–1.5 之间，
// 越接近 1 说明大小事件按指数分布，越偏离说明损伤模式越集中。
const (
	// BTypicalLower 常见带下界。
	BTypicalLower = 0.8

	// BTypicalUpper 常见带上界。
	BTypicalUpper = 1.5
)
