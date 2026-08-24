package cli

// 退出码约定。错误通过 stderr 报告，同时用非零退出码
// 让脚本可以判断拟合是否成功。
const (
	// ExitOK 成功。
	ExitOK = 0
	// ExitUsage 用法错误（未知子命令、缺参数）。
	ExitUsage = 2
	// ExitData 输入数据错误（文件不存在、JSON 不合法、校验失败）。
	ExitData = 3
	// ExitFit 拟合错误（结果不合法、b 值非正）。
	ExitFit = 4
	// ExitIO 输出写入失败。
	ExitIO = 5
)
