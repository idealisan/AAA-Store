package pages

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/idealisan/AAA-Store/internal/components"
	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/download"
	"github.com/idealisan/AAA-Store/internal/state"
	"github.com/idealisan/AAA-Store/internal/theme"
)

// Home 是发现应用页。
func Home(store *state.Store, manager *download.Manager) core.Node {
	cards := make([]core.Node, 0, len(data.Apps))
	for i := range data.Apps {
		app := &data.Apps[i]
		cards = append(cards, components.AppCard(app, manager.Start, func(app *data.App) {
			openDetail(store, app)
		}))
	}

	return components.ScrollPage(
		components.PageHeader("发现应用", "浏览来自互联网公开资源的应用", sourceSafetyLink(store)),
		categoryRow(),
		components.Grid(cards...),
		infoBar(),
	)
}

// sourceSafetyLink 打开来源与安全说明；第一版暂时落到设置页。
func sourceSafetyLink(store *state.Store) core.Node {
	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        theme.Pts(6),
			Cursor:     core.CursorPointer,
		},
		OnPress: func(core.PressEvent) {
			openSettings(store)
		},
		Children: []core.Node{
			core.Icon{
				SVG:   lucide.ShieldCheck(),
				Style: core.Style{FontSize: theme.Pts(14), Color: theme.Main},
			},
			core.Text{
				Content: "来源与安全说明",
				Style:   theme.Txt(12, theme.Main),
			},
		},
	}
}

func categoryRow() core.Node {
	categories := []string{"全部", "办公效率", "开发工具", "影音图像", "系统工具", "网络聊天"}
	buttons := make([]core.Node, 0, len(categories))
	for i, name := range categories {
		variant := ui.ButtonSecondary
		if i == 0 {
			variant = ui.ButtonPrimary
		}
		buttons = append(buttons, ui.Button{
			Text:    name,
			Variant: variant,
			Size:    ui.SizeSmall,
			Style: core.Style{
				Height:       theme.Plen(32),
				Padding:      theme.Edges(16, 0, 16, 0),
				CornerRadius: theme.Pts(16),
			},
		})
	}
	return core.View{
		Style: core.Style{
			Direction: core.Row,
			Gap:       theme.Pts(8),
			Margin:    theme.Edges(0, 0, 0, 20),
		},
		Children: buttons,
	}
}

func infoBar() core.Node {
	return core.View{
		Style: core.Style{
			Background:   theme.InfoBg,
			BorderWidth:  theme.Pts(1),
			BorderColor:  theme.InfoBorder,
			CornerRadius: theme.Pts(10),
			Padding:      theme.Edges(16, 12, 16, 12),
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          theme.Pts(10),
			Margin:       core.Edges{Top: theme.Pts(24)},
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          theme.Plen(18),
					Height:         theme.Plen(18),
					Background:     theme.Main,
					CornerRadius:   theme.Pts(9),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				Children: []core.Node{
					core.Text{
						Content: "i",
						Style:   theme.Txt(11, theme.Hex(0xff, 0xff, 0xff, 0xff)).Merge(core.Style{FontWeight: 700}),
					},
				},
			},
			core.Text{
				Content: "下载前展示来源，下载后校验文件完整性。",
				Style:   theme.Txt(12, theme.Hex(0x1e, 0x40, 0xaf, 0xff)),
			},
		},
	}
}
