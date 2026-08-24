// Package grfit 实现 Gutenberg–Richter 关系的拟合。
//
// 给定一组声发射事件幅度（dB），换算为当量震级 M 后，
// 用最大似然（Aki 估计）拟合 log10 N(>=M) = a - b*M。
// 拟合结果包含 b 值、a 值、事件数、残差与可信度标记。
package grfit

import (
	"errors"
	"fmt"

	"ae-bval/internal/ae"
)

// 方法枚举：拟合使用的算法。
type Method int

const (
	// MethodMLE 是 Aki 最大似然估计（默认）。
	MethodMLE Method = iota
	// MethodLSQ 是最小二乘线性回归，作为对照手段。
	MethodLSQ
)

// String 返回方法的展示名。
func (m Method) String() string {
	switch m {
	case MethodMLE:
		return "mle"
	case MethodLSQ:
		return "lsq"
	}
	return "unknown"
}

// Fit 是拟合主入口：先做前置校验，再按参数指定方法拟合。
// 校验失败或拟合结果不合法时返回 error。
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
	return res, nil
}

// FitMLE 是使用最大似然拟合的快捷方式。
func FitMLE(set *ae.EventSet) (*Result, error) {
	return Fit(set, FitParams{Method: MethodMLE})
}

// FitLSQ 是使用最小二乘拟合的快捷方式。
func FitLSQ(set *ae.EventSet) (*Result, error) {
	return Fit(set, FitParams{Method: MethodLSQ})
}

// FitFromAmplitudes 直接接收幅度切片拟合，适合脚本与测试。
func FitFromAmplitudes(amplitudesDB []float64, p FitParams) (*Result, error) {
	set, err := ae.NewEventSetFromAmplitudes("", amplitudesDB)
	if err != nil {
		return nil, err
	}
	return Fit(set, p)
}
