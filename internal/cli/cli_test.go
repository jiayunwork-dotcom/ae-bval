package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

const tensileJSON = `{"label":"tensile-ae","events":[40.1,40.2,40.3,40.5,40.8,41.0,41.5,42.0,42.5,43.0,43.5,44.0,44.5,45.0,46.0,47.0,48.0,49.0,50.0,51.0,52.0,53.0,54.0,55.0,56.0,57.0,58.0,59.0,60.0,62.0]}`

func runApp(t *testing.T, args []string, stdin string) (int, string, string) {
	t.Helper()
	app := NewApp()
	var out, errBuf bytes.Buffer
	app.Stdout = &out
	app.Stderr = &errBuf
	app.Stdin = strings.NewReader(stdin)
	code := app.Run(context.Background(), args)
	return code, out.String(), errBuf.String()
}

func TestCLIFitEndToEnd(t *testing.T) {
	code, out, errOut := runApp(t, []string{"fit", "-"}, tensileJSON)
	if code != ExitOK {
		t.Errorf("exit code = %d, want %d; stderr: %s", code, ExitOK, errOut)
	}
	for _, field := range []string{"b = ", "a = ", "N = 30", "可信: true", "方法: mle"} {
		if !strings.Contains(out, field) {
			t.Errorf("output missing %q; got:\n%s", field, out)
		}
	}
}

func TestCLIReportFields(t *testing.T) {
	code, out, errOut := runApp(t, []string{"fit", "-", "--table"}, tensileJSON)
	if code != ExitOK {
		t.Errorf("exit code = %d, want %d; stderr: %s", code, ExitOK, errOut)
	}
	if !strings.Contains(out, "事件: 30 条") {
		t.Errorf("report missing event count; got:\n%s", out)
	}
	if !strings.Contains(out, "累积频度对照") {
		t.Errorf("report missing frequency table; got:\n%s", out)
	}
	if !strings.Contains(out, "残差 RMS") {
		t.Errorf("report missing residual line; got:\n%s", out)
	}
}

func TestCLIMissingFile(t *testing.T) {
	code, _, errOut := runApp(t, []string{"fit", "/no/such/events.json"}, "")
	if code != ExitData {
		t.Errorf("exit code = %d, want %d", code, ExitData)
	}
	if !strings.Contains(errOut, "读取事件文件失败") {
		t.Errorf("stderr missing read error, got: %s", errOut)
	}
}

func TestCLIMalformedJSON(t *testing.T) {
	code, _, errOut := runApp(t, []string{"fit", "-"}, "{not json")
	if code != ExitData {
		t.Errorf("exit code = %d, want %d", code, ExitData)
	}
	if errOut == "" {
		t.Errorf("stderr empty, want parse error message")
	}
}

func TestCLIUsageError(t *testing.T) {
	code, _, errOut := runApp(t, []string{"fit"}, "")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(errOut, "需要一个事件文件路径") {
		t.Errorf("stderr missing usage hint, got: %s", errOut)
	}
}

func TestCLIUnknownCommand(t *testing.T) {
	code, _, errOut := runApp(t, []string{"explode"}, "")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(errOut, "未知子命令") {
		t.Errorf("stderr missing unknown-command message, got: %s", errOut)
	}
}

func TestCLIVersion(t *testing.T) {
	code, out, _ := runApp(t, []string{"version"}, "")
	if code != ExitOK {
		t.Errorf("exit code = %d, want %d", code, ExitOK)
	}
	if !strings.Contains(out, "ae-bval") {
		t.Errorf("version output missing program name, got: %s", out)
	}
}
