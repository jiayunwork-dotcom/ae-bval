package grfit

import (
	"sort"

	"ae-bval/internal/ae"
)

// 交叉规则。一组不变量用于核验拟合对幅度变换的行为：
//
//  1. 平移：整表幅度同时加一个常数，b 必须保持不变（a 相应变化）。
//  2. 小事件加倍：把低幅度事件复制一倍，频度低端抬高，b 变大。
//  3. 大事件加倍：把高幅度事件复制一倍，频度高端抬高，b 变小。
//
// 这些规则源自指数分布的最大似然性质，拟合实现必须满足。

// ShiftCompare 记录平移前后两次拟合的结果对照。
type ShiftCompare struct {
	BeforeB, AfterB float64
	BeforeA, AfterA float64
	DeltaDB         float64
	BDrift          float64
}

// CompareShift 把整表平移 deltaDB 后重新拟合，返回对照。
func CompareShift(set *ae.EventSet, deltaDB float64, p FitParams) (*ShiftCompare, error) {
	before, err := Fit(set, p)
	if err != nil {
		return nil, err
	}
	shifted := set.ShiftDB(deltaDB)
	after, err := Fit(shifted, p)
	if err != nil {
		return nil, err
	}
	return &ShiftCompare{
		BeforeB: before.B,
		AfterB:  after.B,
		BeforeA: before.A,
		AfterA:  after.A,
		DeltaDB: deltaDB,
		BDrift:  after.B - before.B,
	}, nil
}

// MaxShiftDrift 计算平移前后 b 值最大漂移。deltaDB 列表给出要尝试的平移量。
func MaxShiftDrift(set *ae.EventSet, deltasDB []float64, p FitParams) (float64, error) {
	base, err := Fit(set, p)
	if err != nil {
		return 0, err
	}
	maxDrift := 0.0
	for _, d := range deltasDB {
		shifted := set.ShiftDB(d)
		fit, err := Fit(shifted, p)
		if err != nil {
			return 0, err
		}
		drift := abs(fit.B - base.B)
		if drift > maxDrift {
			maxDrift = drift
		}
	}
	return maxDrift, nil
}

// 加倍操作：把最小（或最大）的若干事件复制进集合。
// 用于验证"小事件加倍 b 变大、大事件加倍 b 变小"。

// DuplicateSmallest 把幅度最小的 k 个事件各复制一份，返回新集合。
// 若 k 超过事件数则复制全部。
func DuplicateSmallest(set *ae.EventSet, k int) *ae.EventSet {
	sorted := set.SortByAmplitude()
	if k > sorted.Len() {
		k = sorted.Len()
	}
	extra := make([]ae.Event, 0, k)
	for i := 0; i < k; i++ {
		extra = append(extra, sorted.Events[i])
	}
	dup := NewEventSetCopy(set)
	dup = dup.Append(ae.NewEventSet("dup-small", extra))
	return dup
}

// DuplicateLargest 把幅度最大的 k 个事件各复制一份，返回新集合。
func DuplicateLargest(set *ae.EventSet, k int) *ae.EventSet {
	sorted := set.SortByAmplitude()
	n := sorted.Len()
	if k > n {
		k = n
	}
	extra := make([]ae.Event, 0, k)
	for i := n - k; i < n; i++ {
		extra = append(extra, sorted.Events[i])
	}
	dup := NewEventSetCopy(set)
	dup = dup.Append(ae.NewEventSet("dup-large", extra))
	return dup
}

// NewEventSetCopy 是 ae.NewEventSet 的别名，语义强调拷贝。
func NewEventSetCopy(set *ae.EventSet) *ae.EventSet {
	return set.Clone()
}

// 幅度分位助手：median 阈值以下视为小事件，以上视为大事件。

// SplitByMedian 按幅度中位数把集合切成小事件与大事件两半。
// 返回 (小事件集, 大事件集)，各包含取整后的一半。
func SplitByMedian(set *ae.EventSet) (*ae.EventSet, *ae.EventSet) {
	sorted := set.SortByAmplitude()
	mid := sorted.Len() / 2
	if mid == 0 {
		mid = 1
	}
	smallEvents := append([]ae.Event{}, sorted.Events[:mid]...)
	largeEvents := append([]ae.Event{}, sorted.Events[mid:]...)
	return ae.NewEventSet("small", smallEvents), ae.NewEventSet("large", largeEvents)
}

// BAfterSmallDoubling 返回小事件翻倍后的 b 值，用于方向断言。
func BAfterSmallDoubling(set *ae.EventSet, p FitParams) (float64, error) {
	mid := set.Len() / 2
	if mid < 1 {
		mid = 1
	}
	dup := DuplicateSmallest(set, mid)
	res, err := Fit(dup, p)
	if err != nil {
		return 0, err
	}
	return res.B, nil
}

// BAfterLargeDoubling 返回大事件翻倍后的 b 值。
func BAfterLargeDoubling(set *ae.EventSet, p FitParams) (float64, error) {
	mid := set.Len() / 2
	if mid < 1 {
		mid = 1
	}
	dup := DuplicateLargest(set, mid)
	res, err := Fit(dup, p)
	if err != nil {
		return 0, err
	}
	return res.B, nil
}

// sortAscending 按幅度升序排事件切片（本地辅助）。
func sortAscending(events []ae.Event) {
	sort.Slice(events, func(i, j int) bool {
		return events[i].AmplitudeDB < events[j].AmplitudeDB
	})
}
