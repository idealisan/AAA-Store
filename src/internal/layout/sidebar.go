package layout

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/idealisan/AAA-Store/internal/components"
	"github.com/idealisan/AAA-Store/internal/state"
	"github.com/idealisan/AAA-Store/internal/theme"
)

type navItem struct {
	id       string
	text     string
	svg      *core.SVG
	disabled bool
	tag      string
}

// Sidebar 是左侧导航。
func Sidebar(store *state.Store) core.Node {
	page := store.Page.Get()

	discover := []navItem{
		{id: "home", text: "首页", svg: lucide.House()},
		{id: "categories", text: "分类", svg: lucide.LayoutGrid()},
		{id: "downloads", text: "下载管理", svg: lucide.Download()},
	}
	local := []navItem{
		{id: "installed", text: "已安装", svg: lucide.HardDrive(), disabled: true, tag: "P1"},
		{id: "updates", text: "软件更新", svg: lucide.RefreshCw(), disabled: true, tag: "P1"},
	}

	rows := []core.Node{sectionLabel("发现", 0)}
	for _, item := range discover {
		rows = append(rows, navEntry(store, item, page))
	}
	rows = append(rows, sectionLabel("本机", 16))
	for _, item := range local {
		rows = append(rows, navEntry(store, item, page))
	}
	rows = append(rows, ui.Spacer{}, sidebarFooter(store, page))

	return core.View{
		Style: core.Style{
			Width:       theme.Plen(208),
			Background:  theme.Card,
			BorderWidth: 0,
			Borders:     core.Edges{Right: theme.Pts(1)},
			BorderColor: theme.Border,
			Direction:   core.Column,
			Padding:     theme.Edges(0, 24, 0, 0),
		},
		Children: rows,
	}
}

func sectionLabel(text string, top float64) core.Node {
	return core.Text{
		Content: text,
		Style: theme.Txt(11, theme.WeakText).Merge(core.Style{
			Margin: theme.Edges(28, top, 0, 8),
		}),
	}
}

func navEntry(store *state.Store, item navItem, page string) core.Node {
	active := item.id == page
	if item.id == "home" && page == "detail" {
		active = true
	}
	row := navRow(item, active)
	if item.disabled {
		return row
	}
	return components.Pressable(row, func(core.PressEvent) {
		store.Navigate(item.id)
	})
}

func navRow(item navItem, active bool) core.Node {
	fg := theme.SubText
	bg := core.Color(0)
	if item.disabled {
		fg = theme.WeakText
	}
	if active {
		fg = theme.Main
		bg = theme.NavActive
	}

	children := []core.Node{
		core.Icon{
			SVG:   item.svg,
			Style: core.Style{FontSize: theme.Pts(16), Color: fg},
		},
		core.Text{
			Content: item.text,
			Style:   theme.Txt(14, fg).Merge(core.Style{FontWeight: 500}),
		},
	}
	if item.tag != "" {
		children = append(children, ui.Spacer{}, core.View{
			Style: core.Style{
				Background:   theme.InputBg,
				CornerRadius: theme.Pts(9),
				Padding:      theme.Edges(7, 2, 7, 2),
			},
			Children: []core.Node{
				core.Text{
					Content: item.tag,
					Style:   theme.Txt(10, theme.WeakText),
				},
			},
		})
	}

	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Height:       theme.Plen(40),
			Padding:      theme.Edges(16, 0, 16, 0),
			Margin:       theme.Edges(12, 2, 12, 2),
			CornerRadius: theme.Pts(8),
			Background:   bg,
			Gap:          theme.Pts(10),
		},
		Children: children,
	}
}

func sidebarFooter(store *state.Store, page string) core.Node {
	settingsColor := theme.SubText
	if page == "settings" {
		settingsColor = theme.Main
	}
	return core.View{
		Style: core.Style{
			Direction:   core.Row,
			AlignItems:  core.AlignCenter,
			Padding:     theme.Edges(20, 12, 16, 12),
			BorderWidth: 0,
			Borders:     core.Edges{Top: theme.Pts(1)},
			BorderColor: theme.Border,
			Gap:         theme.Pts(8),
		},
		Children: []core.Node{
			components.Dot(theme.Success, 8),
			core.Text{
				Content: "互联网资源模式",
				Style:   theme.Txt(12, theme.SubText),
			},
			ui.Spacer{},
			components.Pressable(
				components.IconLabel(lucide.Settings(), "设置", settingsColor, 13),
				func(core.PressEvent) {
					store.Navigate("settings")
				},
			),
		},
	}
}
