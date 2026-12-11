package theme

import "github.com/nsgo-dev/nsgo/core"

// Hex 把 0xRRGGBBAA 的分量拼成 core.Color。
func Hex(r, g, b, a uint8) core.Color {
	return core.Color(uint32(r)<<24 | uint32(g)<<16 | uint32(b)<<8 | uint32(a))
}

// 界面配色。颜色集中在这里，页面只引用语义名。
var (
	Bg         = Hex(0xf5, 0xf7, 0xfa, 0xff)
	Card       = Hex(0xff, 0xff, 0xff, 0xff)
	Border     = Hex(0xe4, 0xe7, 0xec, 0xff)
	Main       = Hex(0x25, 0x63, 0xeb, 0xff)
	MainText   = Hex(0x1f, 0x29, 0x37, 0xff)
	SubText    = Hex(0x66, 0x70, 0x85, 0xff)
	WeakText   = Hex(0x98, 0xa2, 0xb3, 0xff)
	Success    = Hex(0x12, 0xb7, 0x6a, 0xff)
	Error      = Hex(0xd9, 0x2d, 0x20, 0xff)
	RowBg      = Hex(0xee, 0xf1, 0xf4, 0xff)
	InfoBg     = Hex(0xef, 0xf6, 0xff, 0xff)
	InfoBorder = Hex(0xdb, 0xeb, 0xff, 0xff)
	NavActive  = Hex(0xea, 0xf1, 0xff, 0xff)
	InputBg    = Hex(0xf2, 0xf4, 0xf7, 0xff)
	InputKeyBg = Hex(0xe9, 0xee, 0xf5, 0xff)
)

// Pts 用于 core.Points 字段。
func Pts(v float64) core.Points {
	return core.Points(v)
}

// Plen 用于 core.Length 字段。
func Plen(v float64) core.Length {
	return core.Pt(core.Points(v))
}

// Edges 按 左、上、右、下 的顺序生成边距。
func Edges(l, t, r, b float64) core.Edges {
	return core.Edges{Left: Pts(l), Top: Pts(t), Right: Pts(r), Bottom: Pts(b)}
}

// Txt 是文本的默认样式：字号和颜色。
func Txt(size float64, c core.Color) core.Style {
	return core.Style{
		FontSize: Pts(size),
		Color:    c,
	}
}

// CardSurface 是白底、细边框、圆角的卡片容器样式。
func CardSurface() core.Style {
	return core.Style{
		Background:   Card,
		BorderWidth:  Pts(1),
		BorderColor:  Border,
		CornerRadius: Pts(12),
	}
}

// BorderBottomOnly 清掉统一边框，只保留底边，用于列表分隔。
func BorderBottomOnly(c core.Color) core.Style {
	return core.Style{
		BorderWidth: 0,
		Borders:     core.Edges{Bottom: Pts(1)},
		BorderColor: c,
	}
}

// BorderTopOnly 清掉统一边框，只保留顶边。
func BorderTopOnly(c core.Color) core.Style {
	return core.Style{
		BorderWidth: 0,
		Borders:     core.Edges{Top: Pts(1)},
		BorderColor: c,
	}
}

// BorderRightOnly 清掉统一边框，只保留右边。
func BorderRightOnly(c core.Color) core.Style {
	return core.Style{
		BorderWidth: 0,
		Borders:     core.Edges{Right: Pts(1)},
		BorderColor: c,
	}
}
