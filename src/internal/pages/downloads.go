package pages

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/idealisan/AAA-Store/internal/components"
	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/download"
	"github.com/idealisan/AAA-Store/internal/state"
	"github.com/idealisan/AAA-Store/internal/theme"
)

// Downloads 是下载管理页：页面只负责把状态与操作接到组件上。
func Downloads(store *state.Store, manager *download.Manager) core.Node {
	return components.ScrollPage(
		components.PageHeader("下载管理", "下载、校验和安装任务集中在这里", nil),
		core.Dynamic(func(*core.Scope) core.Node {
			return downloadsList(store, manager)
		}),
		components.Footnote("任务状态、来源地址和校验结果会保留，便于失败后重试与排查。"),
	)
}

// downloadsList 读取任务列表，任务进度变化时只重建这张列表。
func downloadsList(store *state.Store, manager *download.Manager) core.Node {
	tasks := store.Tasks()

	rows := make([]core.Node, 0, len(tasks))
	for i, task := range tasks {
		rows = append(rows, components.DownloadTaskRow(
			task,
			taskActions(task, manager),
			i == len(tasks)-1,
		))
	}
	if len(rows) == 0 {
		rows = append(rows, components.EmptyState("暂无下载任务，去首页挑选一个应用吧。"))
	}
	return components.CardList(rows...)
}

func taskActions(task *data.DownloadTask, manager *download.Manager) []core.Node {
	buttonStyle := func(width float64) core.Style {
		return core.Style{Width: theme.Plen(width), Height: theme.Plen(32)}
	}

	switch task.Status {
	case data.TaskDownloading:
		return []core.Node{ui.Button{
			Text:    "取消",
			Variant: ui.ButtonOutline,
			Size:    ui.SizeSmall,
			Style:   buttonStyle(80),
			OnPress: func() { manager.Cancel(task) },
		}}
	case data.TaskReady:
		return []core.Node{
			ui.Button{
				Text:    "打开目录",
				Variant: ui.ButtonOutline,
				Size:    ui.SizeSmall,
				Style:   buttonStyle(96),
				OnPress: func() { manager.OpenDir(task) },
			},
			ui.Button{
				Text:    "安装",
				Variant: ui.ButtonPrimary,
				Size:    ui.SizeSmall,
				Style:   buttonStyle(80),
				OnPress: func() { manager.Install(task) },
			},
		}
	case data.TaskFailed, data.TaskCancelled:
		return []core.Node{ui.Button{
			Text:    "重试",
			Variant: ui.ButtonPrimary,
			Size:    ui.SizeSmall,
			Style:   buttonStyle(80),
			OnPress: func() { manager.Retry(task) },
		}}
	}
	return nil
}
