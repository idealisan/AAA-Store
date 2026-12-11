package layout

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/download"
	"github.com/idealisan/AAA-Store/internal/state"
	"github.com/idealisan/AAA-Store/internal/theme"
)

// Shell 是顶栏 + 左侧导航 + 内容区的主框架。
func Shell(store *state.Store, manager *download.Manager) core.Node {
	return core.View{
		Style: core.Style{
			Width:      core.Pct(100),
			Height:     core.Pct(100),
			Background: theme.Bg,
			Direction:  core.Column,
		},
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				return TopBar(store)
			}),
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  theme.Plen(0),
					Direction:  core.Row,
				},
				Children: []core.Node{
					core.Dynamic(func(*core.Scope) core.Node {
						return Sidebar(store)
					}),
					ContentArea(store, manager),
				},
			},
		},
	}
}
