# 0003 UI 分层与组件架构

本文记录第一版 UI 的代码组织方式。目标是让页面可以继续增加，而不把界面、状态和下载流程重新写回一个大文件。

## 一、分层与依赖方向

依赖只能从上往下，不能反向引用，也不能形成环。

| 层 | 目录 | 职责 |
|---|---|---|
| 入口 | `src/cmd/aaa-store` | 只创建窗口和运行参数 |
| 应用装配 | `src/internal/app` | 创建 Store 和下载管理器，挂载主界面 |
| 壳层 | `src/internal/layout` | 顶栏、侧栏、内容区和页面切换 |
| 页面 | `src/internal/pages` | 组装页面、连接状态和操作，不沉淀通用控件 |
| 组件 | `src/internal/components` | 可复用 UI 组件，不依赖 `state`、`download` |
| 主题 | `src/internal/theme` | 颜色、字号、间距、卡片等视觉约定 |
| 状态 | `src/internal/state` | 页面、详情应用、下载任务等共享 signal |
| 领域逻辑 | `src/internal/download`、`src/internal/data` | 下载状态机、模拟数据 |
| 资源 | `src/assets` | 随二进制内嵌的图标等资源 |

`components` 只接收数据、回调和 `core.Node`，不直接读取全局状态；因此同一个组件可以放到首页、分类、搜索结果或后续的新页面里。

## 二、组件清单

| 文件 | 组件 | 用途 |
|---|---|---|
| `components/page.go` | `ScrollPage` | 内容页统一滚动容器与 24px 页面边距 |
|  | `PageHeader` | 页面标题、副标题和可选右侧操作 |
|  | `Section` | 分类区块，包含标题、数量和正文 |
|  | `Grid` | 应用卡片网格，按 296px 卡片和 16px 间距换行 |
|  | `Footnote`、`EmptyState` | 页脚提示、空列表占位 |
| `components/card.go` | `Card`、`CardList` | 白底圆角卡片、列表卡片 |
|  | `InfoRow` | “标签 - 值”信息行 |
|  | `SettingCard` | 设置页说明卡片 |
| `components/app_card.go` | `AppCard` | 首页、分类页共用应用卡片 |
| `components/task_row.go` | `DownloadTaskRow`、`TaskSubInfo` | 下载任务行、进度、状态和固定操作列 |
| `components/widgets.go` | `IconLabel`、`Pressable`、`Badge`、`Pill`、`Dot`、`IconWell` | 小型通用控件 |

页面中仍然保留少量和具体业务强相关的结构，例如详情页的校验步骤条、截图占位、应用信息面板。它们只在一个页面使用，暂时不提升为通用组件；第二次出现时再提取。

## 三、页面组装约定

- 所有内容页使用 `components.ScrollPage`，避免各自设置不同的外边距。
- 首页、分类、下载、设置使用 `components.PageHeader`，标题和副标题间距一致。
- 卡片间距采用 4 / 8 / 12 / 16 / 24 px；页面边距 24px，区块间距 24px。
- 应用卡片保持 296px 宽，内容区不足三列时自然降为两列，不压缩文字和按钮。
- 下载任务的状态列和操作列固定宽度，任务状态变化时右边缘不跳动；最后一个任务不画底部分隔线。

## 四、响应式状态与更新规则

`state.Store` 是页面共享状态，由 `state.New(cx)` 在根组件中创建并显式传递，不使用包级全局状态。

- 页面切换由 `core.Dynamic` 按 `Store.Page` 重建内容区。
- 下载列表由独立 `core.Dynamic` 订阅任务版本号，进度变化只重建列表，不重建顶栏和侧栏。
- 下载管理器不直接从后台协程写 signal。后台模拟通过 `Scope.Post` 回到视图协程，再更新状态。
- 每次任务变化都复制任务并发布新快照，渲染中的旧快照不被修改；取消、重试、安装通过代数标记作废旧的后台任务。

这些约束避免了界面在渲染过程中读到半更新的任务，也避免增量布局漏更新造成的错位。

## 五、窗口与验证

- 默认窗口 1200 × 760，最小 960 × 640。
- 顶部和左侧固定，内容区滚动；详情页左右卡片等高。
- 布局回归使用 `nsgotest` 的 `Dump()` 检查坐标和尺寸，覆盖 1200 与 960 两种宽度，以及下载中、待安装、已完成、已取消等状态。
- 当前无头环境不能输出像素截图；需要真实窗口截图时，先征得用户同意再运行带窗口的测试。