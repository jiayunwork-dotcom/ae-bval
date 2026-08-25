package grfit

import (
	"errors"
	"fmt"

	"ae-bval/internal/ae"
)

type Method int

const (
	MethodMLE Method = iota
	MethodLSQ
)

func (m Method) String() string {
	switch m {
	case MethodMLE:
		return "mle"
	case MethodLSQ:
		return "lsq"
	}
	return "unknown"
}

func Fit(set *ae.EventSet, p FitParams) (*Result, error) {
	if set == nil {
		return nil, errors.New("grfit: 事件集为空")
	}
	if err := set.Validate(); err != nil {
		return nil, err
	}
	method := p.Method
	if method != MethodMLE && method != MethodLSQ {
		return nil, fmt.Errorf("grfit: 未知拟合方法 %d", method)
	}
	var res *Result
	var err error
	switch method {
	case MethodMLE:
		res, err = fitAki(set)
	case MethodLSQ:
		res, err = fitLSQ(set)
	}
	if err != nil {
		return nil, err
	}
	if err := validateB(res.B); err != nil {
		return nil, err
	}
	res.Method = method
	res.Credible = res.evaluateCredibility(set)
	applyStoredB(res)
	return res, nil
}

func FitMLE(set *ae.EventSet) (*Result, error) {
	return Fit(set, FitParams{Method: MethodMLE})
}

func FitLSQ(set *ae.EventSet) (*Result, error) {
	return Fit(set, FitParams{Method: MethodLSQ})
}

func FitFromAmplitudes(amplitudesDB []float64, p FitParams) (*Result, error) {
	set, err := ae.NewEventSetFromAmplitudes("", amplitudesDB)
	if err != nil {
		return nil, err
	}
	return Fit(set, p)
}
