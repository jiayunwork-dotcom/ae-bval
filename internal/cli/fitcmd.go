package cli

import (
	"context"
	"fmt"

	"ae-bval/internal/grfit"
)

// fit 子命令实现：读取事件文件、拟合、打印报告。

// runFit 执行 fit 子命令。args 形如 ["example/tensile-ae.json", "--method", "lsq"]。
func (a *App) runFit(ctx context.Context, args []string) int {
	parsed, err := ParseFitArgs(args)
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: %v\n", err)
		return ExitUsage
	}

	set, err := LoadEventSet(ctx, parsed.Path, a.Stdin)
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: %v\n", err)
		return classifyInputError(err)
	}

	params := grfit.FitParams{Method: parsed.Method}
	result, err := grfit.Fit(set, params)
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: 拟合失败: %v\n", err)
		return ExitFit
	}

	sum, err := set.Summarize()
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: %v\n", err)
		return ExitData
	}

	rep := FitReport{
		Result:    result,
		Uncertain: grfit.ComputeUncertainty(result),
		Set:       set,
		Method:    params.MethodName(),
		InputPath: parsed.Path,
		Summary:   sum,
	}
	if err := WriteFitReport(a.Stdout, rep); err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: 写输出失败: %v\n", err)
		return ExitIO
	}
	if parsed.WithTable {
		if err := WriteTable(a.Stdout, set, result); err != nil {
			fmt.Fprintf(a.Stderr, "ae-bval: 写输出失败: %v\n", err)
			return ExitIO
		}
	}
	return ExitOK
}

// runSummary 执行 summary 子命令：只打印事件集摘要。
func (a *App) runSummary(ctx context.Context, args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(a.Stderr, "ae-bval: summary 需要一个事件文件路径")
		return ExitUsage
	}
	set, err := LoadEventSet(ctx, args[0], a.Stdin)
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: %v\n", err)
		return classifyInputError(err)
	}
	sum, err := set.Summarize()
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: %v\n", err)
		return ExitData
	}
	fmt.Fprintln(a.Stdout, sum.String())
	fmt.Fprintf(a.Stdout, "去重幅度数: %d\n", sum.DistinctAmplitude)
	return ExitOK
}
