package cli

import (
	"fmt"

	"ae-bval/internal/ae"
	"ae-bval/internal/grfit"
)

type FitReport struct {
	Result     *grfit.Result
	Uncertain  grfit.Uncertainty
	Set        *ae.EventSet
	Method     string
	InputPath  string
	Summary    ae.Summary
	TableShown bool
}

func WriteFitReport(w ioWriter, rep FitReport) error {
	sum := rep.Summary
	if _, err := fmt.Fprintf(w, "文件: %s\n", rep.InputPath); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "事件: %d 条，幅度 %.1f..%.1f dB，跨度 %.1f dB\n",
		sum.Count, sum.MinDB, sum.MaxDB, sum.SpanDB); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "方法: %s\n", rep.Method); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "b = %.3f\n", rep.Result.B); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "a = %.3f\n", rep.Result.A); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "N = %d\n", rep.Result.N); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "残差 RMS = %.3f\n", rep.Result.RMSResidual); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "b 标准误 = %.3f\n", rep.Uncertain.StdErr); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "可信: %v（%s）\n", rep.Result.Credible, rep.Result.ExplainCredible()); err != nil {
		return err
	}
	return nil
}

func WriteTable(w ioWriter, set *ae.EventSet, res *grfit.Result) error {
	if _, err := fmt.Fprintln(w, ""); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "累积频度对照（log10 N(>=M)）:"); err != nil {
		return err
	}
	table := set.CumulativeFrequencies()
	for _, p := range table.NonZeroPoints() {
		pred := res.Line(p.Magnitude)
		line := ae.FormatTableRow(p.Magnitude, p.EventsAbove, p.Log10Freq, pred)
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}

type ioWriter interface {
	Write(p []byte) (int, error)
}
