package ae

import (
	"encoding/json"
	"fmt"
	"io"
)

// 输入解码。事件集可以从三种 JSON 形态读取：
//
//  1. 纯数值数组：[42.5, 47.0, ...]，每个元素是一个事件的幅度 dB。
//  2. 对象数组：[{"amplitude_db": 42.5}, ...]，可携带来源与时刻。
//  3. 包容器：{"label":"...","events":[...]}，事件数组再按上面两种形态解析。
//
// 三种形态都按"全部事件参与统计"处理，不丢弃任何事件。

// rawContainer 是包容器形态的最小结构。
type rawContainer struct {
	Label  string          `json:"label"`
	Events json.RawMessage `json:"events"`
}

// rawEvent 是对象数组形态的单条记录。
type rawEvent struct {
	AmplitudeDB *float64 `json:"amplitude_db"`
	SourceID    string   `json:"source_id"`
	TimeMS      float64  `json:"time_ms"`
}

// DecodeEventSet 从字节流解析事件集。
func DecodeEventSet(data []byte) (*EventSet, error) {
	trimmed := trimSpace(data)
	if len(trimmed) == 0 {
		return nil, ErrNoEvents
	}
	switch trimmed[0] {
	case '[':
		return decodeArray(trimmed)
	case '{':
		return decodeObject(trimmed)
	default:
		return nil, fmt.Errorf("ae: 无法识别的事件表 JSON：以 %q 开头", trimmed[0])
	}
}

// ReadEventSet 从 io.Reader 读取并解析事件集。
func ReadEventSet(r io.Reader) (*EventSet, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("ae: 读取事件数据失败: %w", err)
	}
	return DecodeEventSet(data)
}

// decodeArray 解析顶层数值数组形态。
func decodeArray(data []byte) (*EventSet, error) {
	var amps []float64
	if err := json.Unmarshal(data, &amps); err != nil {
		return nil, fmt.Errorf("ae: 事件表不是数值数组: %w", err)
	}
	if len(amps) == 0 {
		return nil, ErrNoEvents
	}
	return NewEventSetFromAmplitudes("", amps)
}

// decodeObject 解析对象形态：可能是事件对象数组，也可能是带 label 的包容器。
func decodeObject(data []byte) (*EventSet, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, fmt.Errorf("ae: 事件表不是合法 JSON 对象: %w", err)
	}
	if raw, ok := probe["events"]; ok {
		label := ""
		if l, ok := probe["label"]; ok {
			if err := json.Unmarshal(l, &label); err != nil {
				return nil, fmt.Errorf("ae: label 必须是字符串: %w", err)
			}
		}
		inner, err := DecodeEventSet(raw)
		if err != nil {
			return nil, err
		}
		inner.Label = label
		return inner, nil
	}
	if _, ok := probe["amplitude_db"]; ok {
		return decodeEventObjects(data)
	}
	return nil, fmt.Errorf("ae: 对象里既没有 events 也没有 amplitude_db 字段")
}

// decodeEventObjects 解析顶层事件对象数组形态。
func decodeEventObjects(data []byte) (*EventSet, error) {
	var items []rawEvent
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("ae: 事件对象数组解析失败: %w", err)
	}
	if len(items) == 0 {
		return nil, ErrNoEvents
	}
	events := make([]Event, 0, len(items))
	for i, it := range items {
		if it.AmplitudeDB == nil {
			return nil, fmt.Errorf("ae: 第 %d 条事件缺少 amplitude_db 字段", i)
		}
		ev := Event{
			AmplitudeDB: *it.AmplitudeDB,
			SourceID:    it.SourceID,
			TimeMS:      it.TimeMS,
		}
		if !finite(ev.AmplitudeDB) {
			return nil, fmt.Errorf("ae: 第 %d 条事件幅度 %v 不是有限数", i, ev.AmplitudeDB)
		}
		events = append(events, ev)
	}
	return NewEventSet("", events), nil
}

// trimSpace 去除首尾空白。返回的切片可能仍指向原内存。
func trimSpace(data []byte) []byte {
	start, end := 0, len(data)
	for start < end && isSpace(data[start]) {
		start++
	}
	for end > start && isSpace(data[end-1]) {
		end--
	}
	return data[start:end]
}

// isSpace 判断字节是否为空白。
func isSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r':
		return true
	}
	return false
}
