package cli

import (
	"fmt"
	"strings"

	"ae-bval/internal/grfit"
)

// 参数解析。fit 子命令支持可选 --method 与 --table 标志。

// FitArgs 是 fit 子命令解析后的参数。
type FitArgs struct {
	Path      string
	Method    grfit.Method
	WithTable bool
}

// ParseFitArgs 解析 fit 子命令参数。
// 第一个非标志参数是事件文件路径，随后是可选标志。
func ParseFitArgs(args []string) (FitArgs, error) {
	out := FitArgs{Method: grfit.MethodMLE}
	positional := []string{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--method" || arg == "-m":
			if i+1 >= len(args) {
				return out, fmt.Errorf("--method 需要参数 mle 或 lsq")
			}
			i++
			m, err := parseMethod(args[i])
			if err != nil {
				return out, err
			}
			out.Method = m
		case arg == "--table" || arg == "-t":
			out.WithTable = true
		case arg == "--help" || arg == "-h":
			return out, fmt.Errorf("用法: fit <events.json> [--method mle|lsq] [--table]")
		case strings.HasPrefix(arg, "-") && arg != "-":
			return out, fmt.Errorf("未知标志 %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) == 0 {
		return out, fmt.Errorf("fit 需要一个事件文件路径（JSON）")
	}
	if len(positional) > 1 {
		return out, fmt.Errorf("fit 只接受一个事件文件路径，收到 %d 个", len(positional))
	}
	out.Path = positional[0]
	return out, nil
}

// parseMethod 把字符串映射为拟合方法。
func parseMethod(s string) (grfit.Method, error) {
	switch strings.ToLower(s) {
	case "mle":
		return grfit.MethodMLE, nil
	case "lsq":
		return grfit.MethodLSQ, nil
	default:
		return 0, fmt.Errorf("未知方法 %q（可选 mle 或 lsq）", s)
	}
}
