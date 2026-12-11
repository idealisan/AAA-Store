package data

// App 是应用商店中的一个条目。
type App struct {
	ID        string
	Name      string
	Developer string
	Version   string
	SizeMB    int
	Icon      string
	Desc      string
	Category  string
	Source    string
}

// Apps 是第一版的模拟数据。接入真实数据源后由仓储层替换。
var Apps = []App{
	{ID: "doc-editor", Name: "文档编辑器", Developer: "示例开发者", Version: "1.0.0", SizeMB: 48, Icon: "文", Desc: "轻量级文档编写与排版工具，支持多种常见格式。", Category: "办公效率", Source: "示例来源站点"},
	{ID: "code-editor", Name: "代码编辑器", Developer: "示例开发者", Version: "2.3.1", SizeMB: 120, Icon: "码", Desc: "支持多语言语法高亮的代码编辑器。", Category: "开发工具", Source: "示例来源站点"},
	{ID: "image-viewer", Name: "图片查看器", Developer: "示例开发者", Version: "1.2.0", SizeMB: 32, Icon: "图", Desc: "快速打开常见图片格式，支持缩放与旋转。", Category: "影音图像", Source: "示例来源站点"},
	{ID: "compress-tool", Name: "压缩工具", Developer: "示例开发者", Version: "3.1.0", SizeMB: 18, Icon: "压", Desc: "支持 ZIP、7Z、RAR 等常见压缩格式。", Category: "系统工具", Source: "示例来源站点"},
	{ID: "music-player", Name: "音乐播放器", Developer: "示例开发者", Version: "4.0.2", SizeMB: 64, Icon: "音", Desc: "本地音乐管理与播放，支持歌词显示。", Category: "影音图像", Source: "示例来源站点"},
	{ID: "downloader", Name: "下载工具", Developer: "示例开发者", Version: "1.5.0", SizeMB: 24, Icon: "下", Desc: "多线程下载与断点续传。", Category: "网络聊天", Source: "示例来源站点"},
	{ID: "browser", Name: "网页浏览器", Developer: "示例开发者", Version: "5.7.0", SizeMB: 96, Icon: "浏", Desc: "基于 WebKit 的轻量浏览器。", Category: "网络聊天", Source: "示例来源站点"},
	{ID: "note-app", Name: "笔记应用", Developer: "示例开发者", Version: "1.8.3", SizeMB: 28, Icon: "记", Desc: "云同步笔记与本地 Markdown 编辑。", Category: "办公效率", Source: "示例来源站点"},
}

// Categories 是分类页的固定展示顺序。
var Categories = []string{"办公效率", "开发工具", "影音图像", "系统工具", "网络聊天"}

// ByCategory 返回某个分类下的应用；返回的是切片内元素的地址，避免复制。
func ByCategory(category string) []*App {
	out := make([]*App, 0, len(Apps))
	for i := range Apps {
		if Apps[i].Category == category {
			out = append(out, &Apps[i])
		}
	}
	return out
}
