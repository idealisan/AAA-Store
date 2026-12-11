package components

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/idealisan/AAA-Store/internal/theme"
)

// ScrollPage 是内容页统一的滚动容器：24px 页面边距、纵向排列。
func ScrollPage(children ...core.Node) core.Node {
	return ui.ScrollView{
		Children:     children,
		ContentStyle: core.Style{Padding: theme.Edges(24, 24, 24, 24)},
		Style:        core.Style{FlexGrow: 1},
	}
}

// PageHeader 是页面标题和副标题；action 放在标题行右侧，没有则传 nil。
func PageHeader(title, subtitle string, action core.Node) core.Node {
	titleRow := core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
		},
		Children: []core.Node{
			core.Text{
				Content: title,
				Style:   theme.Txt(24, theme.MainText).Merge(core.Style{FontWeight: 700}),
			},
			ui.Spacer{},
		},
	}
	if action != nil {
		titleRow.Children = append(titleRow.Children, action)
	}

	children := []core.Node{titleRow}
	if subtitle != "" {
		children = append(children, core.Text{
			Content: subtitle,
			Style:   theme.Txt(13, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 6, 0, 20)}),
		})
	}
	return core.View{
		Style:    core.Style{Direction: core.Column},
		Children: children,
	}
}

// Section 是分类页的一个区块：标题、数量和正文，底部留 24px 间距。
func Section(title string, count int, body core.Node) core.Node {
	header := core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        theme.Pts(10),
			Margin:     theme.Edges(0, 0, 0, 12),
		},
		Children: []core.Node{
			core.Text{
				Content: title,
				Style:   theme.Txt(16, theme.MainText).Merge(core.Style{FontWeight: 600}),
			},
		},
	}
	if count >= 0 {
		header.Children = append(header.Children, Pill(fmt.Sprintf("%d 款", count)))
	}

	return core.View{
		Style: core.Style{
			Direction: core.Column,
			Margin:    theme.Edges(0, 0, 0, 24),
		},
		Children: []core.Node{header, body},
	}
}

// Grid 是应用卡片的自适应网格，296px 卡片按 16px 间距换行。
func Grid(cards ...core.Node) core.Node {
	return core.View{
		Style: core.Style{
			Direction: core.Row,
			Wrap:      core.Wrap,
			Gap:       theme.Pts(16),
		},
		Children: cards,
	}
}

// Footnote 是页面末尾的弱化提示文字。
func Footnote(text string) core.Node {
	return core.Text{
		Content: text,
		Style:   theme.Txt(11, theme.WeakText),
	}
}

// EmptyState 是列表为空时的占位行。
func EmptyState(text string) core.Node {
	return core.View{
		Style: core.Style{
			Padding: theme.Edges(20, 28, 20, 28),
		},
		Children: []core.Node{
			core.Text{
				Content: text,
				Style:   theme.Txt(13, theme.WeakText),
			},
		},
	}
}
