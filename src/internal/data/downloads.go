package data

// TaskStatus 是下载任务状态机的状态。
type TaskStatus string

const (
	TaskWaiting     TaskStatus = "等待下载"
	TaskDownloading TaskStatus = "下载中"
	TaskVerifying   TaskStatus = "校验中"
	TaskReady       TaskStatus = "待安装"
	TaskInstalling  TaskStatus = "安装中"
	TaskDone        TaskStatus = "已完成"
	TaskFailed      TaskStatus = "下载失败"
	TaskCancelled   TaskStatus = "已取消"
)

// DownloadTask 是一个下载、校验与安装任务。
type DownloadTask struct {
	App          *App
	Status       TaskStatus
	Progress     float64
	DownloadedMB int
	SpeedMBps    float64
	Err          string
}

// DownloadsState 用 Version 触发界面刷新；Tasks 里是任务指针本身。
type DownloadsState struct {
	Version int
	Tasks   []*DownloadTask
}

// DownloadsEqual 只比较版本号，任务内容的变更由 Version 表达。
func DownloadsEqual(a, b DownloadsState) bool {
	return a.Version == b.Version
}
