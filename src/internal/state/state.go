package state

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/data"
)

// Store 保存界面共享的 signal。New 在 Root 中调用一次，由组件显式传递，
// 避免使用包级全局状态；每次挂载都会得到独立的一份。
type Store struct {
	Downloads *core.Signal[data.DownloadsState]
	DetailApp *core.Signal[*data.App]
	Page      *core.Signal[string]
}

// New 在 cx 上创建一份界面状态。
func New(cx *core.Scope) *Store {
	return &Store{
		Downloads: core.NewSignalFunc(cx, data.DownloadsState{}, data.DownloadsEqual),
		DetailApp: core.NewSignal(cx, (*data.App)(nil)),
		Page:      core.NewSignal(cx, "home"),
	}
}

// Navigate 切换当前页面。
func (s *Store) Navigate(page string) {
	s.Page.Set(page)
}

// Tasks 返回当前下载任务列表。
func (s *Store) Tasks() []*data.DownloadTask {
	return s.Downloads.Get().Tasks
}

// UpdateTasks 替换任务列表并递增版本号，让 signal 的比较函数检测到变化。
func (s *Store) UpdateTasks(tasks []*data.DownloadTask) {
	s.Downloads.Update(func(prev data.DownloadsState) data.DownloadsState {
		return data.DownloadsState{Version: prev.Version + 1, Tasks: tasks}
	})
}
