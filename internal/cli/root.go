// Package cli 提供 ae-bval 的命令行界面。
//
// 支持子命令：
//
//	fit <json-file> [--method mle|lsq]   拟合 GR 关系并打印报告
//	summary <json-file>                  打印事件集摘要
//	version                              打印版本
//	help                                 打印帮助
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
)

// Version 是程序版本号。
const Version = "1.0.0"

// App 承载 CLI 的全部依赖，便于测试注入 stdout/stderr。
type App struct {
	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
	Getwd  func() (string, error)
}

// NewApp 构造默认 App。
func NewApp() *App {
	return &App{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Stdin:  os.Stdin,
		Getwd:  os.Getwd,
	}
}

// Run 解析参数并执行子命令，返回进程退出码。
// 所有错误都通过 stderr 输出，成功信息走 stdout。
func (a *App) Run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		a.printUsage()
		return ExitOK
	}
	switch args[0] {
	case "fit":
		return a.runFit(ctx, args[1:])
	case "summary":
		return a.runSummary(ctx, args[1:])
	case "check":
		return a.runCheck(ctx, args[1:])
	case "version":
		fmt.Fprintf(a.Stdout, "ae-bval %s\n", Version)
		return ExitOK
	case "help", "-h", "--help":
		a.printUsage()
		return ExitOK
	default:
		fmt.Fprintf(a.Stderr, "ae-bval: 未知子命令 %q\n", args[0])
		a.printUsage()
		return ExitUsage
	}
}

// printUsage 输出用法说明。
func (a *App) printUsage() {
	fmt.Fprint(a.Stdout, `ae-bval - 声发射 Gutenberg-Richter b 值核算

用法:
  ae-bval fit <events.json> [--method mle|lsq]
  ae-bval summary <events.json>
  ae-bval check <events.json>
  ae-bval version
  ae-bval help

fit 输出: b 值、a 值、事件数 N、可信度标记与拟合残差。
默认方法 mle（Aki 最大似然）。输入 JSON 为幅度数组，
也可为对象数组或带 label/events 的包容器。

示例:
  ae-bval fit example/tensile-ae.json
`)
}
