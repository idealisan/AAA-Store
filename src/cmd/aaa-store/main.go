// AAA-Store 第一版桌面应用商店 UI 骨架。
//
// 入口只负责启动窗口，界面按 app / layout / pages / components / state /
// download / data / theme 分层，便于后续接入真实数据源和下载器。
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/app"
)

func main() {
	nsgo.Run(app.Root,
		nsgo.WindowSize(1200, 760),
		nsgo.WindowTitleBar(core.TitleBarDefault, 0),
		nsgo.WindowConstraints(core.WindowConstraints{
			MinWidth:  960,
			MinHeight: 640,
		}),
	)
}
