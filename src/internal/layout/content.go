package layout

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/download"
	"github.com/idealisan/AAA-Store/internal/pages"
	"github.com/idealisan/AAA-Store/internal/state"
	"github.com/idealisan/AAA-Store/internal/theme"
)

// ContentArea 根据当前页面渲染右侧内容。动态区域只在当前页变化时重建，
// 页面内部的局部状态各自维护自己的动态区域。
func ContentArea(store *state.Store, manager *download.Manager) core.Node {
	return core.View{
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   theme.Plen(0),
			MinHeight:  theme.Plen(0),
			Background: theme.Bg,
			Direction:  core.Column,
		},
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				return contentBody(store, manager)
			}),
		},
	}
}

func contentBody(store *state.Store, manager *download.Manager) core.Node {
	switch store.Page.Get() {
	case "home":
		return pages.Home(store, manager)
	case "categories":
		return pages.Categories(store, manager)
	case "detail":
		app := store.DetailApp.Get()
		if app != nil {
			return pages.Detail(store, manager, app)
		}
		return core.Text{
			Content: "未选择应用",
			Style:   theme.Txt(14, theme.SubText),
		}
	case "downloads":
		return pages.Downloads(store, manager)
	case "settings":
		return pages.Settings()
	default:
		return pages.Home(store, manager)
	}
}
