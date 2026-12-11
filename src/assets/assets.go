package assets

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo/core"
)

// AppIcon 是随二进制内嵌的应用图标，运行时不依赖工作目录。
//
//go:embed app-icon.png
var AppIcon []byte

// AppIconSource 是图标在 core.Image 中使用的来源。
var AppIconSource = core.ImageSource{Data: AppIcon}
