package layout

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/idealisan/AAA-Store/assets"
	"github.com/idealisan/AAA-Store/internal/components"
	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/state"
	"github.com/idealisan/AAA-Store/internal/theme"
)

// TopBar 是品牌、全局搜索、下载和设置入口。
func TopBar(store *state.Store) core.Node {
	return core.View{
		Style: core.Style{
			Width:       core.Pct(100),
			Height:      theme.Plen(64),
			Background:  theme.Card,
			BorderWidth: 0,
			Borders:     core.Edges{Bottom: theme.Pts(1)},
			BorderColor: theme.Border,
			Direction:   core.Row,
			AlignItems:  core.AlignCenter,
			Padding:     theme.Edges(20, 0, 20, 0),
			Gap:         theme.Pts(16),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:      theme.Plen(180),
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
				},
				Children: []core.Node{brandMark(store)},
			},
			ui.Spacer{},
			searchBox(),
			ui.Spacer{},
			core.View{
				Style: core.Style{
					Width:          theme.Plen(180),
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyEnd,
				},
				Children: []core.Node{topActions(store)},
			},
		},
	}
}

func brandMark(store *state.Store) core.Node {
	return components.Pressable(
		core.View{
			Style: core.Style{
				Direction:  core.Row,
				AlignItems: core.AlignCenter,
				Gap:        theme.Pts(12),
			},
			Children: []core.Node{
				core.Image{
					Source:     assets.AppIconSource,
					ResizeMode: core.Cover,
					Label:      "AAA-Store",
					Style: core.Style{
						Width:        theme.Plen(32),
						Height:       theme.Plen(32),
						CornerRadius: theme.Pts(8),
					},
				},
				core.Text{
					Content: "AAA-Store",
					Style:   theme.Txt(20, theme.MainText).Merge(core.Style{FontWeight: 600}),
				},
			},
		},
		func(core.PressEvent) {
			store.Navigate("home")
		},
	)
}

func searchBox() core.Node {
	return core.View{
		Style: core.Style{
			Width:        theme.Plen(480),
			Height:       theme.Plen(36),
			Background:   theme.InputBg,
			BorderWidth:  theme.Pts(1),
			BorderColor:  theme.Border,
			CornerRadius: theme.Pts(9),
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Padding:      theme.Edges(12, 0, 10, 0),
			Gap:          theme.Pts(8),
			Cursor:       core.CursorText,
		},
		Children: []core.Node{
			core.Icon{
				SVG:   lucide.Search(),
				Style: core.Style{FontSize: theme.Pts(15), Color: theme.SubText},
			},
			core.Text{
				Content: "搜索软件、开发者",
				Style:   theme.Txt(13, theme.SubText),
			},
			ui.Spacer{},
			core.View{
				Style: core.Style{
					Background:   theme.InputKeyBg,
					CornerRadius: theme.Pts(5),
					Padding:      theme.Edges(6, 2, 6, 2),
				},
				Children: []core.Node{
					core.Text{
						Content: "Ctrl K",
						Style:   theme.Txt(10, theme.SubText),
					},
				},
			},
		},
	}
}

func topActions(store *state.Store) core.Node {
	children := []core.Node{
		components.Pressable(
			components.IconLabel(lucide.Download(), "下载管理", theme.MainText, 16),
			func(core.PressEvent) {
				store.Navigate("downloads")
			},
		),
		core.Dynamic(func(*core.Scope) core.Node {
			if n := activeTaskCount(store); n > 0 {
				return components.Badge(fmt.Sprintf("%d", n), theme.Main, theme.Hex(0xff, 0xff, 0xff, 0xff))
			}
			return core.Group{}
		}),
	}
	children = append(children,
		core.View{
			Style: core.Style{
				Width:      theme.Plen(1),
				Height:     theme.Plen(20),
				Background: theme.Border,
				Margin:     theme.Edges(2, 0, 2, 0),
			},
		},
		components.Pressable(
			components.IconLabel(lucide.Settings(), "设置", theme.MainText, 16),
			func(core.PressEvent) {
				store.Navigate("settings")
			},
		),
	)

	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        theme.Pts(10),
		},
		Children: children,
	}
}

func activeTaskCount(store *state.Store) int {
	count := 0
	for _, task := range store.Tasks() {
		switch task.Status {
		case data.TaskWaiting, data.TaskDownloading, data.TaskVerifying, data.TaskInstalling:
			count++
		}
	}
	return count
}
