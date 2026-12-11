# AAA-Store

AAA-Store 是一个使用 [nsgo](https://github.com/nsgo-dev/nsgo) 库开发的桌面版应用商店。

## 项目定位

本项目面向 PC 桌面用户，提供应用发现、检索、查看详情、下载与安装等应用商店能力，产品形态对标 360 软件管家、联想应用商店、腾讯软件管理等 PC 应用商店。

与上述产品不同的是，AAA-Store 计划使用互联网上的既有资源提供应用安装包、应用图标、截图、版本信息等内容，而不是由本项目自行托管这些资源。本项目重点负责资源的组织、检索、展示，以及下载、安装等桌面侧流程。

## 建设原则

- **不重复托管应用资源**：优先引用互联网上的公开资源或原始发布渠道，具体数据源以实际实现为准。
- **重视安全与合规**：对下载来源、文件完整性、软件签名和版权信息进行校验或明确提示，避免把“来自互联网”等同于“可信”。
- **桌面体验优先**：围绕搜索、分类浏览、应用详情、下载管理和本机软件管理等高频场景设计界面。
- **渐进式实现**：先完成核心应用商店闭环，再逐步评估软件更新、卸载、推荐、评价等扩展能力。

## 技术栈

- 开发语言与运行框架：Go 1.27、[nsgo](https://github.com/nsgo-dev/nsgo) v0.6.0。
- 目标平台：PC 桌面端；第一版使用模拟数据和模拟下载状态机。
- 应用图标：`src/assets/app-icon.png`，由 `src/assets/assets.go` 通过 `go:embed` 内嵌。

## 目录结构

```
src/
  cmd/aaa-store/        程序入口
  assets/               内嵌图标资源
  internal/
    app/                装配 Store、下载管理器、主界面
    layout/             顶栏、侧栏、内容区壳层
    pages/              首页、分类、详情、下载、设置页面
    components/         通用 UI 组件
    theme/              颜色、字号、间距、卡片样式
    state/              共享 signal 与页面/任务状态
    download/           下载状态机与后台模拟
    data/               模拟应用和下载任务数据
docs/                   调研、设计与架构文档
dist/                   本地构建制品，不提交
TMP/                    临时文件与调试输出，不提交
```

依赖方向为 `app → layout → pages → components → theme`，`download` 与 `state` 为页面提供领域逻辑和共享状态；`components` 不反向依赖页面、状态或下载管理器。详细约定见 [docs/0003-ui-architecture.md](docs/0003-ui-architecture.md)。

## 运行与构建

在本仓库的 `src/` 目录执行：

```bash
# 运行
go run ./cmd/aaa-store

# 测试
go test ./...

# 构建到仓库根目录 dist/
go build -o ../dist/AAA-Store.exe ./cmd/aaa-store
```

## 当前状态

第一版为 UI 骨架：首页、分类、详情、下载管理、设置页面，以及模拟下载、校验、安装状态机已经完成，界面按组件和分层组织，支持 1200 × 760 默认窗口和 960 × 640 最小窗口。当前不接真实数据源；竞品功能与 UI 调研见 [docs/0001-pc-app-store-research.md](docs/0001-pc-app-store-research.md)，初步 UI 布局方案见 [docs/0002-ui-layout-design.md](docs/0002-ui-layout-design.md)。

## 说明

本项目与 360、联想、腾讯等厂商及其应用商店产品无隶属或合作关系。本文提及相关产品仅用于说明产品对标与调研对象。