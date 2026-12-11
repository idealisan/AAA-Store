package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func startDump(t *testing.T) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, Root, nsgotest.Size(1200, 760))
}

func startNarrow(t *testing.T) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, Root, nsgotest.Size(960, 640))
}

func TestDumpHome(t *testing.T) {
	app := startDump(t)
	t.Log("\n" + app.Dump())
}

func TestDumpCategories(t *testing.T) {
	app := startDump(t)
	app.Press("text:分类")
	t.Log("\n" + app.Dump())
}

func TestDumpDetail(t *testing.T) {
	app := startDump(t)
	app.Press("text:文档编辑器")
	t.Log("\n" + app.Dump())
}

func TestDumpDownloads(t *testing.T) {
	app := startDump(t)
	app.Press("text:下载管理 >> nth=1")
	t.Log("\n" + app.Dump())
}

func TestDumpSettings(t *testing.T) {
	app := startDump(t)
	app.Press("text:设置 >> nth=1")
	t.Log("\n" + app.Dump())
}

func TestDumpDownloading(t *testing.T) {
	app := startDump(t)
	app.Press("role:button 安装 >> nth=0")
	t.Log("\n" + app.Dump())
}

func TestDumpNarrowHome(t *testing.T) {
	app := startNarrow(t)
	t.Log("\n" + app.Dump())
}

func TestDumpNarrowDetail(t *testing.T) {
	app := startNarrow(t)
	app.Press("text:文档编辑器")
	t.Log("\n" + app.Dump())
}

func TestDumpNarrowDownloads(t *testing.T) {
	app := startNarrow(t)
	app.Press("role:button 安装 >> nth=0")
	t.Log("\n" + app.Dump())
}

func TestDumpTaskReady(t *testing.T) {
	app := startDump(t)
	app.Press("role:button 安装 >> nth=0")
	app.WaitFor("role:button 安装", 8*time.Second)
	t.Log("\n" + app.Dump())
}

func TestBadgeStay(t *testing.T) {
	app := startDump(t)
	app.Press("role:button 安装 >> nth=0")
	app.Advance(2 * time.Second)
	t.Log("\n" + app.Dump())
}

func TestBadgeGone(t *testing.T) {
	app := startDump(t)
	app.Press("role:button 安装 >> nth=0")
	app.WaitFor("role:button 取消", 3*time.Second)
	app.Press("role:button 取消")
	app.Advance(200 * time.Millisecond)
	t.Log("\n" + app.Dump())
}

func TestDumpTaskDone(t *testing.T) {
	app := startDump(t)
	app.Press("role:button 安装 >> nth=0")
	app.WaitFor("role:button 安装", 8*time.Second)
	app.Press("role:button 安装")
	app.WaitFor("text:已完成", 5*time.Second)
	t.Log("\n" + app.Dump())
}

func TestDumpTaskCancelled(t *testing.T) {
	app := startDump(t)
	app.Press("role:button 安装 >> nth=0")
	app.WaitFor("role:button 取消", 3*time.Second)
	app.Press("role:button 取消")
	app.WaitFor("text:已取消 >> nth=0", 3*time.Second)
	t.Log("\n" + app.Dump())
}
