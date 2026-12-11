package download

import (
	"fmt"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/state"
)

// Manager 负责下载任务的生命周期，并把变化写回共享状态。
//
// 界面状态只在视图协程上改动：按钮回调本身就在视图协程里执行，后台模拟
// 协程则通过 Scope.Post 提交每一步。这样渲染过程不会读到半更新的任务，
// 增量布局也就不会出现漏更新的错位。任务按值复制后再发布，旧快照保持
// 不变。
type Manager struct {
	store *state.Store
	cx    *core.Scope

	mu  sync.Mutex
	gen map[string]int
}

// NewManager 返回绑定到 store、使用 cx 提交界面更新的下载管理器。
func NewManager(cx *core.Scope, store *state.Store) *Manager {
	return &Manager{store: store, cx: cx, gen: make(map[string]int)}
}

// Start 创建任务并进入下载管理页。若同一应用已在任务列表中则不重复创建。
func (m *Manager) Start(app *data.App) {
	if m.task(app.ID) != nil {
		m.store.Navigate("downloads")
		return
	}

	current := m.store.Tasks()
	tasks := make([]*data.DownloadTask, len(current), len(current)+1)
	copy(tasks, current)
	tasks = append(tasks, &data.DownloadTask{
		App:    app,
		Status: data.TaskDownloading,
	})
	m.store.UpdateTasks(tasks)
	m.store.Navigate("downloads")

	go m.simulate(app.ID, m.nextGen(app.ID))
}

// DownloadOnly 暂时与 Start 相同，后续可拆成只下载不安装。
func (m *Manager) DownloadOnly(app *data.App) {
	m.Start(app)
}

// Cancel 取消任务，但不删除已下载的文件。
func (m *Manager) Cancel(task *data.DownloadTask) {
	appID := task.App.ID
	m.nextGen(appID)
	m.mutate(appID, func(t *data.DownloadTask) bool {
		switch t.Status {
		case data.TaskWaiting, data.TaskDownloading, data.TaskVerifying:
			t.Status = data.TaskCancelled
			return true
		}
		return false
	})
}

// Retry 重置进度并重新进入下载。
func (m *Manager) Retry(task *data.DownloadTask) {
	appID := task.App.ID
	gen := m.nextGen(appID)

	started := false
	m.mutate(appID, func(t *data.DownloadTask) bool {
		switch t.Status {
		case data.TaskFailed, data.TaskCancelled:
			t.Status = data.TaskDownloading
			t.Progress = 0
			t.DownloadedMB = 0
			t.SpeedMBps = 0
			t.Err = ""
			started = true
			return true
		}
		return false
	})
	if started {
		go m.simulate(appID, gen)
	}
}

// Install 模拟安装阶段。
func (m *Manager) Install(task *data.DownloadTask) {
	appID := task.App.ID
	gen := m.nextGen(appID)

	started := false
	m.mutate(appID, func(t *data.DownloadTask) bool {
		if t.Status != data.TaskReady {
			return false
		}
		t.Status = data.TaskInstalling
		started = true
		return true
	})
	if !started {
		return
	}

	go func() {
		time.Sleep(time.Second)
		m.post(func() {
			if m.genOf(appID) != gen {
				return
			}
			m.mutate(appID, func(t *data.DownloadTask) bool {
				if t.Status != data.TaskInstalling {
					return false
				}
				t.Status = data.TaskDone
				return true
			})
		})
	}()
}

// OpenDir 目前只打印目录，接真实下载器后替换为系统文件管理器调用。
func (m *Manager) OpenDir(task *data.DownloadTask) {
	fmt.Println("打开下载目录：", task.App.Name)
}

// simulate 在后台推进下载与校验，每一步都提交到视图协程。
func (m *Manager) simulate(appID string, gen int) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	progress := 0.0
	for range ticker.C {
		if m.genOf(appID) != gen {
			return
		}

		progress += 0.05
		if progress > 1 {
			progress = 1
		}
		step, done := progress, progress >= 1

		m.post(func() {
			if m.genOf(appID) != gen {
				return
			}
			m.mutate(appID, func(t *data.DownloadTask) bool {
				if t.Status != data.TaskDownloading {
					return false
				}
				t.Progress = step
				t.DownloadedMB = int(step * float64(t.App.SizeMB))
				t.SpeedMBps = 2.4
				if done {
					t.Status = data.TaskVerifying
				}
				return true
			})
		})
		if done {
			break
		}
	}

	time.Sleep(800 * time.Millisecond)
	m.post(func() {
		if m.genOf(appID) != gen {
			return
		}
		m.mutate(appID, func(t *data.DownloadTask) bool {
			if t.Status != data.TaskVerifying {
				return false
			}
			t.Status = data.TaskReady
			return true
		})
	})
}

// mutate 复制任务列表后修改指定应用的任务，再整体发布。必须在视图协程上调用。
func (m *Manager) mutate(appID string, fn func(*data.DownloadTask) bool) {
	current := m.store.Tasks()
	tasks := make([]*data.DownloadTask, len(current))
	copy(tasks, current)

	for i, task := range tasks {
		if task.App.ID != appID {
			continue
		}
		next := *task
		if !fn(&next) {
			return
		}
		tasks[i] = &next
		m.store.UpdateTasks(tasks)
		return
	}
}

func (m *Manager) task(appID string) *data.DownloadTask {
	for _, task := range m.store.Tasks() {
		if task.App.ID == appID {
			return task
		}
	}
	return nil
}

func (m *Manager) post(fn func()) {
	m.cx.Post(fn)
}

// nextGen 递增应用的任务代数，使旧的后台模拟不再写入新任务。
func (m *Manager) nextGen(appID string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gen[appID]++
	return m.gen[appID]
}

func (m *Manager) genOf(appID string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.gen[appID]
}
