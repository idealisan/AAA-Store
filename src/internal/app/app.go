package app

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/download"
	"github.com/idealisan/AAA-Store/internal/layout"
	"github.com/idealisan/AAA-Store/internal/state"
)

// Root 初始化共享状态并返回主界面。
func Root(cx *core.Scope) core.Node {
	store := state.New(cx)
	manager := download.NewManager(cx, store)
	return layout.Shell(store, manager)
}
