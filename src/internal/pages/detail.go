package pages

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/idealisan/AAA-Store/internal/components"
	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/download"
	"github.com/idealisan/AAA-Store/internal/state"
	"github.com/idealisan/AAA-Store/internal/theme"
)

// Detail 是应用详情页。
func Detail(store *state.Store, manager *download.Manager, app *data.App) core.Node {
	back := core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			AlignSelf:  core.AlignStart,
			Gap:        theme.Pts(6),
			Cursor:     core.CursorPointer,
			Margin:     theme.Edges(0, 0, 0, 16),
		},
		OnPress: func(core.PressEvent) {
			goHome(store)
		},
		Children: []core.Node{
			core.Icon{
				SVG:   lucide.ArrowLeft(),
				Style: core.Style{FontSize: theme.Pts(14), Color: theme.Main},
			},
			core.Text{
				Content: "返回发现",
				Style:   theme.Txt(13, theme.Main),
			},
		},
	}

	header := components.Card(core.Style{
		Direction:  core.Row,
		AlignItems: core.AlignCenter,
		Gap:        theme.Pts(24),
		Margin:     theme.Edges(0, 0, 0, 24),
	},
		components.IconWell(app.Icon, 80),
		core.View{
			Style: core.Style{
				FlexGrow: 1,
				MinWidth: theme.Plen(0),
			},
			Children: []core.Node{
				core.Text{
					Content:  app.Name,
					MaxLines: 1,
					Style:    theme.Txt(24, theme.MainText).Merge(core.Style{FontWeight: 600}),
				},
				core.Text{
					Content:  app.Developer,
					MaxLines: 1,
					Style:    theme.Txt(13, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 6, 0, 0)}),
				},
				core.View{
					Style: core.Style{
						Direction: core.Row,
						Wrap:      core.Wrap,
						Gap:       theme.Pts(8),
						Margin:    theme.Edges(0, 12, 0, 0),
					},
					Children: []core.Node{
						components.Pill(fmt.Sprintf("版本 %s", app.Version)),
						components.Pill(fmt.Sprintf("%d MB", app.SizeMB)),
						components.Pill("Windows 10/11"),
					},
				},
				core.Text{
					Content: fmt.Sprintf("来源：%s   ·   原始下载地址可查看", app.Source),
					Style:   theme.Txt(12, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 10, 0, 0)}),
				},
			},
		},
		core.View{
			Style: core.Style{
				Width:      theme.Plen(200),
				Direction:  core.Column,
				AlignItems: core.AlignStretch,
				Gap:        theme.Pts(8),
			},
			Children: []core.Node{
				ui.Button{
					Text:    "下载并安装",
					Variant: ui.ButtonPrimary,
					Size:    ui.SizeDefault,
					Style: core.Style{
						Width:  theme.Plen(200),
						Height: theme.Plen(42),
					},
					OnPress: func() {
						manager.Start(app)
					},
				},
				ui.Button{
					Text:    "仅下载",
					Variant: ui.ButtonOutline,
					Size:    ui.SizeDefault,
					Style: core.Style{
						Width:  theme.Plen(200),
						Height: theme.Plen(34),
					},
					OnPress: func() {
						manager.DownloadOnly(app)
					},
				},
				core.Text{
					Content: "安装前再次确认来源与文件信息",
					Style:   theme.Txt(11, theme.WeakText),
				},
			},
		},
	)

	return components.ScrollPage(
		back,
		header,
		verifyBar(),
		detailBody(app),
	)
}

func verifyBar() core.Node {
	return components.Card(core.Style{
		Padding:   theme.Edges(16, 10, 16, 10),
		Direction: core.Row,
		Margin:    theme.Edges(0, 0, 0, 24),
	},
		verifyStep("1", "来源已记录", "原始地址与跳转链路", theme.Main, true),
		divider(),
		verifyStep("2", "下载后校验", "文件大小与哈希", theme.Main, true),
		divider(),
		verifyStep("3", "签名待检查", "安装前展示检查结果", theme.WeakText, false),
	)
}

func verifyStep(num, title, desc string, c core.Color, ok bool) core.Node {
	stepBg := theme.Hex(0xef, 0xf6, 0xff, 0xff)
	if !ok {
		stepBg = theme.InputBg
	}
	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   theme.Plen(0),
			Gap:        theme.Pts(8),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          theme.Plen(20),
					Height:         theme.Plen(20),
					Background:     stepBg,
					CornerRadius:   theme.Pts(10),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				Children: []core.Node{
					core.Text{
						Content: num,
						Style:   theme.Txt(11, c).Merge(core.Style{FontWeight: 700}),
					},
				},
			},
			core.View{
				Style: core.Style{
					FlexGrow: 1,
					MinWidth: theme.Plen(0),
				},
				Children: []core.Node{
					core.Text{
						Content:  title,
						MaxLines: 1,
						Style:    theme.Txt(12, theme.MainText).Merge(core.Style{FontWeight: 600}),
					},
					core.Text{
						Content:  desc,
						MaxLines: 1,
						Style:    theme.Txt(11, theme.SubText),
					},
				},
			},
		},
	}
}

func divider() core.Node {
	return core.View{
		Style: core.Style{
			Width:      theme.Plen(1),
			Height:     theme.Plen(36),
			Background: theme.Border,
			Margin:     theme.Edges(12, 0, 12, 0),
		},
	}
}

func detailBody(app *data.App) core.Node {
	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignStretch,
			Gap:        theme.Pts(16),
		},
		Children: []core.Node{
			components.Card(core.Style{
				FlexGrow: 1,
				MinWidth: theme.Plen(0),
			},
				core.Text{
					Content: "界面截图",
					Style:   theme.Txt(16, theme.MainText).Merge(core.Style{FontWeight: 600, Margin: theme.Edges(0, 0, 0, 16)}),
				},
				core.View{
					Style: core.Style{
						Direction: core.Row,
						Gap:       theme.Pts(16),
					},
					Children: []core.Node{
						screenshotPlaceholder(),
						screenshotPlaceholder(),
						screenshotPlaceholder(),
					},
				},
				core.View{
					Style: core.Style{
						BorderWidth: 0,
						Borders:     core.Edges{Top: theme.Pts(1)},
						BorderColor: theme.RowBg,
						Margin:      theme.Edges(0, 24, 0, 0),
						Padding:     theme.Edges(0, 16, 0, 0),
					},
					Children: []core.Node{
						core.Text{
							Content: "应用简介",
							Style:   theme.Txt(16, theme.MainText).Merge(core.Style{FontWeight: 600, Margin: theme.Edges(0, 0, 0, 8)}),
						},
						core.Text{
							Content: app.Desc,
							Style:   theme.Txt(12, theme.SubText).Merge(core.Style{LineHeightMultiple: 1.6}),
						},
						core.Text{
							Content: "正文来自互联网数据源，加载失败时保留来源信息并允许重试。",
							Style:   theme.Txt(12, theme.SubText).Merge(core.Style{Margin: theme.Edges(0, 8, 0, 0)}),
						},
					},
				},
			),
			appInfoPanel(app),
		},
	}
}

func screenshotPlaceholder() core.Node {
	return core.View{
		Style: core.Style{
			FlexGrow:       1,
			FlexShrink:     core.Shrink(1),
			MinWidth:       theme.Plen(0),
			Height:         theme.Plen(116),
			Background:     theme.InputBg,
			BorderWidth:    theme.Pts(1),
			BorderColor:    theme.Border,
			CornerRadius:   theme.Pts(8),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			core.Text{
				Content: "截图占位",
				Style:   theme.Txt(12, theme.WeakText),
			},
		},
	}
}

func appInfoPanel(app *data.App) core.Node {
	return components.Card(core.Style{
		Width: theme.Plen(336),
	},
		core.Text{
			Content: "应用信息",
			Style:   theme.Txt(16, theme.MainText).Merge(core.Style{FontWeight: 600, Margin: theme.Edges(0, 0, 0, 12)}),
		},
		components.InfoRow("版本", app.Version),
		components.InfoRow("安装包大小", fmt.Sprintf("%d MB", app.SizeMB)),
		components.InfoRow("更新时间", "以数据源为准"),
		components.InfoRow("支持系统", "Windows 10/11"),
		components.InfoRow("来源", app.Source),
		core.Text{
			Content: "查看原始下载地址",
			Style:   theme.Txt(12, theme.Main).Merge(core.Style{Margin: theme.Edges(0, 12, 0, 0)}),
		},
		core.View{
			Style: core.Style{
				Background:   theme.Hex(0xf8, 0xfa, 0xfc, 0xff),
				BorderWidth:  theme.Pts(1),
				BorderColor:  theme.Border,
				CornerRadius: theme.Pts(7),
				Padding:      theme.Edges(10, 8, 10, 8),
				Margin:       core.Edges{Top: theme.Pts(12)},
				Cursor:       core.CursorPointer,
			},
			Children: []core.Node{
				core.Text{
					Content: "报告来源失效",
					Style:   theme.Txt(12, theme.SubText),
				},
			},
		},
	)
}
