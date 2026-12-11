package pages

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/components"
	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/download"
	"github.com/idealisan/AAA-Store/internal/state"
)

// Categories 按分类展示应用。
func Categories(store *state.Store, manager *download.Manager) core.Node {
	children := []core.Node{
		components.PageHeader("分类", "按用途浏览互联网公开资源中的应用", nil),
	}

	for _, category := range data.Categories {
		apps := data.ByCategory(category)
		cards := make([]core.Node, 0, len(apps))
		for _, app := range apps {
			cards = append(cards, components.AppCard(app, manager.Start, func(app *data.App) {
				openDetail(store, app)
			}))
		}
		children = append(children, components.Section(
			category,
			len(apps),
			components.Grid(cards...),
		))
	}

	return components.ScrollPage(children...)
}
