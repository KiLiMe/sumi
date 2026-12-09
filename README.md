# sumi

用 Go + [mygo](https://github.com/egoist/mygo) 写的文本编辑器：多标签、按文件类型语法高亮、文件树侧栏、原生菜单与对话框。

## 构建

```pwsh
pwsh ./Scripts/build.ps1            # 出 build\windows-amd64\sumi.exe
pwsh ./Scripts/build.ps1 -Test      # 先跑 go vet 与 go test
pwsh ./Scripts/build.ps1 -Package   # 出 dist\ 分发包
```

macOS / Linux 用 `./Scripts/build.sh`，开关写作 `--test`、`--clean`、`--package`、`--expect 0.1.0`。

Linux 桌面想装到本机：`./Scripts/build.sh --install`，装进 `~/.local/opt/sumi` 并在应用菜单里加一项（`~/.local/share/applications/sumi.desktop`）。再跑一次就是升级，设置（`~/.config/sumi`）不动。

日常开发：`go tool mygo dev`（热重载）、`go test ./...`（无窗口跑整个界面）。

## 结构

| 路径 | 内容 |
| --- | --- |
| `main.go` | 入口，一行 `app.Run()` |
| `internal/app/` | 应用状态与动作：标签、文件的读写、设置读写、会话、文件树、菜单 |
| `internal/ui/` | 纯绘制：标签栏、编辑器、状态栏、文件树、设置页、命令面板；动作经 `ui.Actions` 回传 |
| `internal/action/` | 动作目录：id、分组、默认键位（纯函数，id 就是文案 key） |
| `internal/palette/` | 命令面板的匹配与排序（纯函数） |
| `internal/symbols/` | 一个文本里的符号：Go 的声明、Markdown 的标题（纯函数） |
| `internal/session/` | 会话文件 `.sumisession` 的解析与序列化（纯函数） |
| `internal/store/` | `settings.json` 的解析、序列化、范围校验（纯函数） |
| `internal/codec/` | 字节与文本互转：认编码、按编码写回（纯函数） |
| `internal/sys/` | 全部 OS 副作用：配置目录、原子写、读文件、列文件夹 |
| `internal/i18n/` | 按 key 说一句话，语言跟随 mygo |
| `internal/fault/` | 故障码与一行含义（纯函数） |
| `locales/` | `en.json` / `zh-Hans.json` 与 `mygo generate` 写出的 `catalog_gen.go` |
| `docs/` | [使用说明](docs/使用说明.md) / [配置参考](docs/配置参考.md) / [故障排查](docs/故障排查.md) / [代码导读](docs/代码导读.md) / [决策记录](docs/decisions.md) |

项目约定见 [AGENTS.md](AGENTS.md)。
