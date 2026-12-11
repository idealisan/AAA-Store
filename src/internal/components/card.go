package components

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/theme"
)

// Card 是白底、细边框、圆角的卡片容器；style 覆盖默认内边距和布局。
func Card(style core.Style, children ...core.Node) core.Node {
	base := theme.CardSurface().Merge(core.Style{
		Padding: theme.Edges(24, 24, 24, 24),
	})
	return core.View{
		Style:    base.Merge(style),
		Children: children,
	}
}

// CardList 是任务、设置项这类列表的外层卡片：裁剪圆角、底部留白。
func CardList(children ...core.Node) core.Node {
	return core.View{
		Style: theme.CardSurface().Merge(core.Style{
			Overflow:  core.Hidden,
			Direction: core.Column,
			Margin:    theme.Edges(0, 0, 0, 16),
		}),
		Children: children,
	}
}

// InfoRow 是应用信息里的“标签 - 值”行。
func InfoRow(label, value string) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Edges{Top: theme.Pts(9), Bottom: theme.Pts(9)},
			BorderWidth:    0,
			Borders:        core.Edges{Bottom: theme.Pts(1)},
			BorderColor:    theme.RowBg,
			Gap:            theme.Pts(12),
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style:   theme.Txt(12, theme.SubText),
			},
			core.Text{
				Content:  value,
				MaxLines: 1,
				Style:    theme.Txt(12, theme.MainText),
			},
		},
	}
}

// SettingCard 是设置页的一张说明卡片。
func SettingCard(title, body string) core.Node {
	return Card(core.Style{
		Padding: theme.Edges(24, 20, 24, 20),
		Margin:  theme.Edges(0, 0, 0, 16),
	}, core.Text{
		Content: title,
		Style:   theme.Txt(16, theme.MainText).Merge(core.Style{FontWeight: 600, Margin: theme.Edges(0, 0, 0, 8)}),
	}, core.Text{
		Content: body,
		Style:   theme.Txt(13, theme.SubText).Merge(core.Style{LineHeightMultiple: 1.5}),
	})
}
