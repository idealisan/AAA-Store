package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func captureApp(t *testing.T, app *nsgotest.App, name string) {
	t.Helper()
	data := app.CapturePNG()
	if len(data) == 0 {
		t.Logf("%s: headless capture skipped", name)
		return
	}
	dir := filepath.Join("..", "..", "..", "TMP", "screens")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create screenshot dir: %v", err)
	}
	path := filepath.Join(dir, name+".png")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write screenshot: %v", err)
	}
	t.Logf("saved %s", path)
}

func TestCaptureHome(t *testing.T) {
	app := startDump(t)
	captureApp(t, app, "home-1200x760")
}

func TestCaptureCategories(t *testing.T) {
	app := startDump(t)
	app.Press("text:分类")
	captureApp(t, app, "categories-1200x760")
}

func TestCaptureDetail(t *testing.T) {
	app := startDump(t)
	app.Press("text:文档编辑器")
	captureApp(t, app, "detail-1200x760")
}

func TestCaptureDownloads(t *testing.T) {
	app := startDump(t)
	app.Press("text:下载管理 >> nth=1")
	captureApp(t, app, "downloads-empty-1200x760")
}

func TestCaptureDownloading(t *testing.T) {
	app := startDump(t)
	app.Press("role:button 安装 >> nth=0")
	captureApp(t, app, "downloads-running-1200x760")
}

func TestCaptureSettings(t *testing.T) {
	app := startDump(t)
	app.Press("text:设置 >> nth=1")
	captureApp(t, app, "settings-1200x760")
}

func TestCaptureNarrowHome(t *testing.T) {
	app := startNarrow(t)
	captureApp(t, app, "home-960x640")
}

func TestCaptureNarrowDetail(t *testing.T) {
	app := startNarrow(t)
	app.Press("text:文档编辑器")
	captureApp(t, app, "detail-960x640")
}

func TestCaptureNarrowDownloads(t *testing.T) {
	app := startNarrow(t)
	app.Press("role:button 安装 >> nth=0")
	captureApp(t, app, "downloads-running-960x640")
}
