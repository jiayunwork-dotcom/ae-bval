package cli

import (
	"context"
	"fmt"
	"io"

	"ae-bval/internal/ae"
	"ae-bval/internal/grfit"
)

type CheckArgs struct {
	Path      string
	ShiftDB   float64
	SmallDup  int
	LargeDup  int
	Tolerance float64
}

type CheckReport struct {
	ShiftDrift       float64
	ShiftBUnchanged  bool
	SmallDupB        float64
	LargeDupB        float64
	BaseB            float64
	SmallLargerThan  bool
	LargeSmallerThan bool
}

func RunChecks(set *ae.EventSet, args CheckArgs) (*CheckReport, error) {
	if err := set.Validate(); err != nil {
		return nil, err
	}
	tol := args.Tolerance
	if tol <= 0 {
		tol = 1e-9
	}
	report := &CheckReport{}

	shifted := set.ShiftDB(args.ShiftDB)
	base, err := grfit.Fit(set, grfit.DefaultParams())
	if err != nil {
		return nil, err
	}
	sft, err := grfit.Fit(shifted, grfit.DefaultParams())
	if err != nil {
		return nil, err
	}
	report.BaseB = base.B
	report.ShiftDrift = abs(sft.B - base.B)
	report.ShiftBUnchanged = report.ShiftDrift <= tol

	smallDup := grfit.DuplicateSmallest(set, args.SmallDup)
	smallFit, err := grfit.Fit(smallDup, grfit.DefaultParams())
	if err != nil {
		return nil, err
	}
	report.SmallDupB = smallFit.B
	report.SmallLargerThan = smallFit.B > base.B

	largeDup := grfit.DuplicateLargest(set, args.LargeDup)
	largeFit, err := grfit.Fit(largeDup, grfit.DefaultParams())
	if err != nil {
		return nil, err
	}
	report.LargeDupB = largeFit.B
	report.LargeSmallerThan = largeFit.B < base.B

	return report, nil
}

func WriteCheckReport(w io.Writer, rep *CheckReport, args CheckArgs) error {
	lines := []string{
		"交叉规则核对:",
		fmt.Sprintf("  平移 %+.0f dB: b 漂移 %.2e，不变=%v", args.ShiftDB, rep.ShiftDrift, rep.ShiftBUnchanged),
		fmt.Sprintf("  小事件加倍: b 由 %.3f 变 %.3f，增大=%v", rep.BaseB, rep.SmallDupB, rep.SmallLargerThan),
		fmt.Sprintf("  大事件加倍: b 由 %.3f 变 %.3f，减小=%v", rep.BaseB, rep.LargeDupB, rep.LargeSmallerThan),
	}
	allOK := rep.ShiftBUnchanged && rep.SmallLargerThan && rep.LargeSmallerThan
	lines = append(lines, fmt.Sprintf("  结论: %v", allOK))
	for _, l := range lines {
		if _, err := fmt.Fprintln(w, l); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) runCheck(ctx context.Context, args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(a.Stderr, "ae-bval: check 需要一个事件文件路径")
		return ExitUsage
	}
	set, err := LoadEventSet(ctx, args[0], a.Stdin)
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: %v\n", err)
		return classifyInputError(err)
	}
	cargs := CheckArgs{
		Path:     args[0],
		ShiftDB:  6.0,
		SmallDup: set.Len() / 2,
		LargeDup: set.Len() / 2,
	}
	rep, err := RunChecks(set, cargs)
	if err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: 核对失败: %v\n", err)
		return ExitFit
	}
	if err := WriteCheckReport(a.Stdout, rep, cargs); err != nil {
		fmt.Fprintf(a.Stderr, "ae-bval: 写输出失败: %v\n", err)
		return ExitIO
	}
	return ExitOK
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
