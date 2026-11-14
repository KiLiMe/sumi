# wt-edit

用 Go + [mygo](https://github.com/egoist/mygo) 写的文本编辑器：多标签、按文件类型语法高亮、原生菜单与对话框。

## 构建

```pwsh
pwsh ./Scripts/build.ps1            # 出 build\windows-amd64\wt-edit.exe
pwsh ./Scripts/build.ps1 -Test      # 先跑 go vet 与 go test
pwsh ./Scripts/build.ps1 -Package   # 出 dist\ 分发包
```

日常开发：`go tool mygo dev`（热重载）、`go test ./...`（无窗口跑整个界面）。

## 结构

| 路径 | 内容 |
| --- | --- |
| `main.go` | 入口，一行 `app.Run()` |
| `internal/app/` | 应用状态与动作：标签、文件的读写、设置读写、菜单 |
| `internal/ui/` | 纯绘制：标签栏、编辑器、状态栏；动作经 `ui.Actions` 回传 |
| `internal/action/` | 动作目录：id、分组、默认键位（纯函数，id 就是文案 key） |
| `internal/store/` | `settings.json` 的解析、序列化、范围校验（纯函数） |
| `internal/sys/` | 全部 OS 副作用：配置目录、原子写、读文件 |
| `internal/i18n/` | 按 key 说一句话，语言跟随 mygo |
| `internal/fault/` | 故障码与一行含义（纯函数） |
| `locales/` | `en.json` / `zh-Hans.json` 与 `mygo generate` 写出的 `catalog_gen.go` |
| `docs/` | 使用说明 / 配置参考 / 键位 / 代码导读 / 决策 / 计划 / 故障排查 |

文档见 `docs/`，改行为的约定见 `AGENTS.md`。
