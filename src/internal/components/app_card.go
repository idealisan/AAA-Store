package components

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/theme"
)

// AppCard 是首页和分类页共用的应用卡片。
func AppCard(app *data.App, onInstall func(*data.App), onOpen func(*data.App)) core.Node {
	install := ui.Button{
		Text:    "安装",
		Variant: ui.ButtonPrimary,
		Size:    ui.SizeDefault,
		Style: core.Style{
			Width:        theme.Plen(72),
			Height:       theme.Plen(32),
			CornerRadius: theme.Pts(7),
		},
		OnPress: func() {
			if onInstall != nil {
				onInstall(app)
			}
		},
	}

	return core.View{
		Style: core.Style{
			Width:        theme.Plen(296),
			MinHeight:    theme.Plen(176),
			Background:   theme.Card,
			BorderWidth:  theme.Pts(1),
			BorderColor:  theme.Border,
			CornerRadius: theme.Pts(12),
			Padding:      theme.Edges(20, 20, 20, 20),
			Direction:    core.Column,
			Cursor:       core.CursorPointer,
		},
		OnPress: func(core.PressEvent) {
			if onOpen != nil {
				onOpen(app)
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
				},
				Children: []core.Node{
					IconWell(app.Icon, 52),
					core.View{
						Style: core.Style{
							FlexGrow: 1,
							MinWidth: theme.Plen(0),
							Margin:   core.Edges{Left: theme.Pts(16)},
						},
						Children: []core.Node{
							core.Text{
								Content:  app.Name,
								MaxLines: 1,
								Style:    theme.Txt(15, theme.MainText).Merge(core.Style{FontWeight: 600}),
							},
							core.Text{
								Content:  app.Developer,
								MaxLines: 1,
								Style:    theme.Txt(12, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 4, 0, 0)}),
							},
						},
					},
				},
			},
			core.Text{
				Content:  app.Desc,
				MaxLines: 1,
				Style:    theme.Txt(12, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 16, 0, 0)}),
			},
			core.Text{
				Content: fmt.Sprintf("版本 %s  ·  %d MB", app.Version, app.SizeMB),
				Style:   theme.Txt(11, theme.WeakText).Merge(core.Style{Margin: theme.Edges(0, 8, 0, 0)}),
			},
			ui.Spacer{},
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        theme.Pts(8),
					Margin:     core.Edges{Top: theme.Pts(12)},
				},
				Children: []core.Node{
					Dot(theme.Success, 8),
					core.Text{
						Content: "互联网来源",
						Style:   theme.Txt(11, theme.SubText),
					},
					ui.Spacer{},
					install,
				},
			},
		},
	}
}
