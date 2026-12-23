# AGENTS.md

## 约定

- 始终以干净、模块化的方式写代码，架构合理、职责分离。不要因为提了需求就硬塞功能。如果找不到自然的方式实现，且认为该重构才能让整体更干净，提前停下来说明。
- 注释解释“为什么”，不复述代码
- 根目录一级目录有变动时，同步更新本文件的路径表。子目录的 AGENTS.md 只记录该目录的约定和路径，路径说明保持简洁，不重复目录内容。
- 执行命令时根据任务类型和预期耗时设置合理的超时限制。
- docs/ 中的文件必须在本文件“路径”表中登记相对路径和简单说明，不在此处写文档内容，有变动时同步更新本文件。
- 项目根路径 AGENTS.md 只写 约定 验证 路径 其他放到 docs

## 验证

- 界面交互与截图用 Viva 自带的 headless 会话验证，不要用 XTest 之类控制用户屏幕。
- 用法：用 `headless.Open(desktop.Configure(page, vapp.Config{...}), nil, headless.Options{Scale: 1})` 打开会话，通过 `Session` 的 `Move` / `Press` / `Release` / `Click` / `DoubleClick` / `Type` / `Keys` 驱动输入，`Frame()` 或 `Snapshot()` 取状态，`Screenshot(path)` 或 `Image()` 保存截图；无头单元测试继续用 `app.Driver`（见 `internal/app/viva_test.go` 的 `openTest`）。

## 路径

- [`main.go`](main.go) 程序入口，一行 `app.Run()`。
- [`internal/app/`](internal/app/) 应用状态与动作：标签、文件读写、设置读写、会话、文件树、菜单。
- [`internal/ui/`](internal/ui/) 纯绘制：标签栏、编辑器、状态栏、文件树、字体窗口、命令面板；动作经 `ui.Actions` 回传。
- [`internal/action/`](internal/action/) 动作目录：id、分组、默认键位（纯函数，id 就是文案 key）。
- [`internal/languages/`](internal/languages/) 语言表：mygo 的，加上 INI（纯函数）。
- [`internal/folding/`](internal/folding/) 每行折叠层级与折叠范围：JSON/INI 按 Notepad4 规则，其他按缩进与括号（纯函数）。
- [`internal/paged/`](internal/paged/) 大文件分页读取：页缓存、稀疏行索引、视口行窗口与按行流式搜索（纯逻辑）。
- [`internal/palette/`](internal/palette/) 命令面板的匹配与排序（纯函数）。
- [`internal/symbols/`](internal/symbols/) 一个文本里的符号：Go 的声明、Markdown 的标题（纯函数）。
- [`internal/session/`](internal/session/) 会话文件 `.sumisession` 的解析与序列化（纯函数）。
- [`internal/draft/`](internal/draft/) 恢复副本的索引与标识。
- [`internal/store/`](internal/store/) TOML 配置、旧版 JSON 和运行状态的解析、序列化、范围校验（纯函数）。
- [`internal/codec/`](internal/codec/) 字节与文本互转：认编码、按编码写回（纯函数）。
- [`internal/sys/`](internal/sys/) 全部 OS 副作用：配置目录（含 `data/` 便携版）、原子写、读文件、列文件夹。
- [`internal/i18n/`](internal/i18n/) 按 key 说一句话，语言跟随 mygo。
- [`internal/fault/`](internal/fault/) 故障码与一行含义（纯函数）。
- [`locales/`](locales/) `en.json` / `zh-Hans.json` 与 `mygo generate` 写出的 `catalog_gen.go`。
- [`Scripts/`](Scripts/) 构建与打包脚本：`build.sh`、`build.ps1`；`dolphin-menu.sh` 装/卸 KDE 的右键项。
- [`docs/`](docs/) 使用与开发文档：[使用说明](docs/使用说明.md)、[配置参考](docs/配置参考.md)、[故障排查](docs/故障排查.md)、[代码导读](docs/代码导读.md)、[决策记录](docs/decisions.md)。
- [vivapad](https://github.com/caichangqing1120/vivapad) 另一个基于 Viva 的跨平台 Go 文本编辑器参考实现。
