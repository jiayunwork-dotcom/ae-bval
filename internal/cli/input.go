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

func LoadEventSetFromReader(ctx context.Context, r io.Reader) (*ae.EventSet, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	return ae.ReadEventSet(r)
}

func SaveResultJSON(r interface{}) ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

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
