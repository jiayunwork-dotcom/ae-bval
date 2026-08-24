package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"ae-bval/internal/ae"
)

// 输入读取。fit 与 summary 子命令共用一套文件读取与解析逻辑。

// LoadEventSet 读取路径指向的 JSON 文件并解析为事件集。
// 路径为 "-" 时从 stdin 读取，方便管道使用。
func LoadEventSet(ctx context.Context, path string, stdin io.Reader) (*ae.EventSet, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	var (
		data []byte
		err  error
	)
	if path == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, fmt.Errorf("读取事件文件失败: %w", err)
	}
	set, err := ae.DecodeEventSet(data)
	if err != nil {
		return nil, err
	}
	return set, nil
}

// LoadEventSetFromReader 从 reader 解析事件集，供测试直接复用。
func LoadEventSetFromReader(ctx context.Context, r io.Reader) (*ae.EventSet, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	return ae.ReadEventSet(r)
}

// SaveResultJSON 把拟合结果序列化为 JSON 文本。
func SaveResultJSON(r interface{}) ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// classifyInputError 把读取阶段的错误映射为退出码。
func classifyInputError(err error) int {
	switch {
	case errors.Is(err, ae.ErrNoEvents):
		return ExitData
	case errors.Is(err, ae.ErrTooFewEvents):
		return ExitData
	case errors.Is(err, ae.ErrSpanTooNarrow):
		return ExitData
	case errors.Is(err, ae.ErrAllEqualAmplitude):
		return ExitData
	default:
		return ExitData
	}
}
