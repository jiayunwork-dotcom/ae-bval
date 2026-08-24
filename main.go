// Command ae-bval 是声发射 Gutenberg–Richter b 值核算工具。
//
// 用法：
//
//	ae-bval fit example/tensile-ae.json
//
// 输出 b、a、事件数 N、可信度标记与拟合残差。
// 子命令分发与报告逻辑在 internal/cli，拟合在 internal/grfit，
// 事件数据与统计在 internal/ae。本文件只负责接线。
package main

import (
	"context"
	"os"

	"ae-bval/internal/cli"
)

func main() {
	app := cli.NewApp()
	ctx := context.Background()
	os.Exit(app.Run(ctx, os.Args[1:]))
}
