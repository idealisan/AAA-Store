package components

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/idealisan/AAA-Store/internal/theme"
)

// IconLabel 是「图标 + 文字」的横向组合。
func IconLabel(svg *core.SVG, label string, c core.Color, iconSize float64) core.Node {
	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        theme.Pts(8),
		},
		Children: []core.Node{
			core.Icon{
				SVG:   svg,
				Style: core.Style{FontSize: theme.Pts(iconSize), Color: c},
			},
			core.Text{
				Content: label,
				Style:   theme.Txt(13, c),
			},
		},
	}
}

// Pressable 给任意节点加上指针光标和点击回调。
func Pressable(child core.Node, onPress func(core.PressEvent)) core.Node {
	return core.View{
		Style: core.Style{
			Cursor: core.CursorPointer,
		},
		OnPress:  onPress,
		Children: []core.Node{child},
	}
}

// Badge 是圆形或胶囊形的小角标。
func Badge(text string, bg, fg core.Color) core.Node {
	return core.View{
		Style: core.Style{
			MinWidth:       theme.Plen(20),
			Height:         theme.Plen(20),
			Background:     bg,
			CornerRadius:   theme.Pts(10),
			Padding:        theme.Edges(6, 0, 6, 0),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			core.Text{
				Content: text,
				Style:   theme.Txt(11, fg).Merge(core.Style{FontWeight: 700}),
			},
		},
	}
}

// Pill 是浅灰底的短标签。
func Pill(text string) core.Node {
	return core.View{
		Style: core.Style{
			Background:   theme.InputBg,
			CornerRadius: theme.Pts(6),
			Padding:      theme.Edges(8, 3, 8, 3),
		},
		Children: []core.Node{
			core.Text{
				Content: text,
				Style:   theme.Txt(11, theme.SubText),
			},
		},
	}
}

// Dot 是状态圆点。
func Dot(c core.Color, size float64) core.Node {
	return core.View{
		Style: core.Style{
			Width:        theme.Plen(size),
			Height:       theme.Plen(size),
			Background:   c,
			CornerRadius: theme.Pts(size / 2),
		},
	}
}

// IconWell 是应用图标的占位块，用字符和底色区分不同应用。
func IconWell(icon string, size float64) core.Node {
	bg := theme.InputBg
	switch icon {
	case "文":
		bg = theme.Hex(0xe8, 0xf0, 0xfe, 0xff)
	case "码":
		bg = theme.Hex(0xec, 0xfd, 0xf3, 0xff)
	case "图":
		bg = theme.Hex(0xff, 0xf4, 0xed, 0xff)
	case "压":
		bg = theme.Hex(0xf4, 0xf3, 0xff, 0xff)
	case "音":
		bg = theme.Hex(0xfe, 0xf3, 0xf2, 0xff)
	case "下":
		bg = theme.Hex(0xef, 0xf8, 0xff, 0xff)
	case "浏":
		bg = theme.Hex(0xff, 0xf4, 0xed, 0xff)
	case "记":
		bg = theme.Hex(0xf4, 0xf3, 0xff, 0xff)
	}

	return core.View{
		Style: core.Style{
			Width:          theme.Plen(size),
			Height:         theme.Plen(size),
			Background:     bg,
			CornerRadius:   theme.Pts(12),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			core.Text{
				Content: icon,
				Style:   theme.Txt(size*0.42, theme.Main).Merge(core.Style{FontWeight: 600}),
			},
		},
	}
}
