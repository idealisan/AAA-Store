package components

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/theme"
)

const taskActionWidth = 184

// DownloadTaskRow 是下载管理页的一行任务：图标、进度信息、状态和操作列。
// actions 放在固定宽度的操作列里，任务状态切换时右边缘不会来回跳动。
func DownloadTaskRow(task *data.DownloadTask, actions []core.Node, last bool) core.Node {
	statusColor := taskStatusColor(task.Status)
	progress := float32(task.Progress)
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	borders := core.Edges{Bottom: theme.Pts(1)}
	if last {
		borders = core.Edges{}
	}

	return core.View{
		Style: core.Style{
			Direction:   core.Row,
			AlignItems:  core.AlignCenter,
			Padding:     theme.Edges(20, 14, 20, 14),
			BorderWidth: 0,
			Borders:     borders,
			BorderColor: theme.Border,
			Gap:         theme.Pts(16),
		},
		Children: []core.Node{
			IconWell(task.App.Icon, 48),
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   theme.Plen(0),
				},
				Children: []core.Node{
					core.Text{
						Content:  task.App.Name,
						MaxLines: 1,
						Style:    theme.Txt(15, theme.MainText).Merge(core.Style{FontWeight: 600}),
					},
					core.Text{
						Content:  fmt.Sprintf("来源：%s", task.App.Source),
						MaxLines: 1,
						Style:    theme.Txt(11, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 4, 0, 0)}),
					},
					core.View{
						Style: core.Style{
							Width:        core.Pct(100),
							Height:       theme.Plen(7),
							Background:   theme.Hex(0xed, 0xf1, 0xf5, 0xff),
							CornerRadius: theme.Pts(3),
							Margin:       theme.Edges(0, 8, 0, 0),
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Width:        core.Pct(progress * 100),
									Height:       theme.Plen(7),
									Background:   statusColor,
									CornerRadius: theme.Pts(3),
								},
							},
						},
					},
					core.Text{
						Content: TaskSubInfo(task),
						Style:   theme.Txt(11, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 6, 0, 0)}),
					},
				},
			},
			core.Text{
				Content:  string(task.Status),
				MaxLines: 1,
				Style: theme.Txt(12, statusColor).Merge(core.Style{
					FontWeight: 600,
					TextAlign:  core.TextAlignEnd,
				}),
			},
			core.View{
				Style: core.Style{
					Width:          theme.Plen(taskActionWidth),
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyEnd,
					Gap:            theme.Pts(8),
				},
				Children: actions,
			},
		},
	}
}

// TaskSubInfo 是任务状态对应的第二行说明文字。
func TaskSubInfo(task *data.DownloadTask) string {
	switch task.Status {
	case data.TaskWaiting:
		return "等待下载"
	case data.TaskDownloading:
		return fmt.Sprintf("%d MB / %d MB · %.1f MB/s", task.DownloadedMB, task.App.SizeMB, task.SpeedMBps)
	case data.TaskVerifying:
		return "下载完成，正在校验文件大小与哈希"
	case data.TaskReady:
		return "下载与校验完成，等待用户确认"
	case data.TaskInstalling:
		return "正在安装，请稍候"
	case data.TaskDone:
		return "下载与安装完成"
	case data.TaskCancelled:
		return "任务已取消，已下载文件仍保留在本地"
	case data.TaskFailed:
		if task.Err == "" {
			return "下载失败，请查看来源后重试"
		}
		return task.Err
	}
	return "状态已更新"
}

func taskStatusColor(status data.TaskStatus) core.Color {
	switch status {
	case data.TaskDownloading, data.TaskVerifying, data.TaskReady:
		return theme.Success
	case data.TaskFailed:
		return theme.Error
	case data.TaskDone, data.TaskCancelled:
		return theme.WeakText
	}
	return theme.Main
}
