# _refs/

第三方开源项目的只读参考，用来对比做法，不参与构建、不被本仓库跟踪（见 `.gitignore`）。

| 目录 | 来源 | 是什么 |
| --- | --- | --- |
| `notepad4/` | https://github.com/zufuliu/notepad4 | Win32 + Scintilla（C++）的文本编辑器：编码识别与转换、文本变换（排序/对齐/去重）、词法器表、折叠策略、自动保存。BSD 3-Clause；内嵌 Scintilla/Lexilla（HPND）。已拉完整历史，`wiki/` 子模块在 `.gitmodules` 里 |
| `FeatherPad/` | https://github.com/tsujan/FeatherPad | Qt（`QPlainTextEdit`）的轻量文本编辑器：状态栏（编码 / 语言 / 行数 / 选中字符 / 字数）、侧栏文件树与会话、替换面板、编码识别、大文件载入、按规则的语法高亮。GPL-3.0（只学做法，不搬实现）；内存里行尾统一 `\n`，只在 UTF-16 与会话文件写回 CRLF |
| `vivapad/` | https://github.com/caichangqing1120/vivapad | Go + Viva 的跨平台文本编辑器（Notepad++ 风格）：大文件打开、Chroma 语法高亮、命令面板、偏好设置。Apache-2.0。浅克隆 |

## 规则

- **只读**：不要修改这里的任何文件，也不要让它们进 `go test ./...`、构建或 CI 的范围（`_refs/` 已被忽略，且 Go 工具链本来就不扫描 `_` 开头的目录，`./...` 走不进来）。

## 新增参考

在 `_refs/` 下 `git clone --depth 1 <url> <名字>`，并补一行到上表。要追历史时在该目录 `git fetch --unshallow`（`notepad4` 已经这样补全过）。
