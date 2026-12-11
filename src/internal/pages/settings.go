package pages

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/components"
)

// Settings 是设置页。第一版只展示资源模式和下载相关选项的骨架。
func Settings() core.Node {
	return components.ScrollPage(
		components.PageHeader("设置", "下载目录、并发数、安装包保留、代理和数据源等选项。", nil),
		components.SettingCard(
			"资源模式：互联网资源",
			"应用安装包、图标和截图来自互联网公开资源，不由本项目托管。下载前展示来源，下载后校验文件完整性。",
		),
		components.SettingCard(
			"下载与安装",
			"默认下载目录、并发任务数、是否保留安装包等设置将在接入真实下载器后开放。",
		),
		components.SettingCard(
			"隐私与数据",
			"第一版不采集使用数据，只保留本地任务记录和来源地址，便于失败排查。",
		),
	)
}
