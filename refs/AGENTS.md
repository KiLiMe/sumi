# refs/

第三方开源项目的只读参考，用来对比做法，不参与构建、不被本仓库跟踪（见 `.gitignore`）。

| 目录 | 来源 | 是什么 |
| --- | --- | --- |
| `TextViewer/` | https://github.com/Oranjekop/TextViewer | Go + MyGo 的原生文本查看/编辑器：大文件后台载入、编码切换（UTF-8/UTF-16/GB18030）、查找替换、Markdown 预览、文本对比、在线更新 |
| `Mayoi/` | https://github.com/sorrycc/Mayoi | Go + MyGo 的代码编辑器：Vim 模式、分栏、文件树、模糊打开、跨文件搜索、Git 面板、终端、SSH 远程、主题 |
| `notepad4/` | https://github.com/zufuliu/notepad4 | Win32 + Scintilla（C++）的文本编辑器：编码识别与转换、文本变换（排序/对齐/去重）、词法器表、折叠策略、自动保存。BSD 3-Clause；内嵌 Scintilla/Lexilla（HPND）。已拉完整历史，`wiki/` 子模块在 `.gitmodules` 里 |
| `FeatherPad/` | https://github.com/tsujan/FeatherPad | Qt（`QPlainTextEdit`）的轻量文本编辑器：状态栏（编码 / 语言 / 行数 / 选中字符 / 字数）、侧栏文件树与会话、替换面板、编码识别、大文件载入、按规则的语法高亮。GPL-3.0（只学做法，不搬实现）；内存里行尾统一 `\n`，只在 UTF-16 与会话文件写回 CRLF |
| `zpad/` | https://github.com/helloxz/zpad | 基于 MyGo 的原生文本编辑器，可参考项目文件树、分屏编辑、Markdown 原生预览及大纲。AGPL-3.0 |

## 规则

- **只读**：不要修改这里的任何文件，也不要让它们进 `go test ./...`、构建或 CI 的范围（`refs/` 已被忽略，且 `refs/go.mod` 让它成为另一个模块，`./...` 走不进来）。
- **学做法，不搬代码**：先确认对方 LICENSE 与本项目兼容，再决定是借鉴思路还是抄实现；抄实现必须保留出处。
- **查证以对方仓库为准**：这些是浅克隆，需要完整历史时在各自目录里 `git fetch --unshallow`。

## 更新

```pwsh
git -C refs/TextViewer pull --ff-only
git -C refs/Mayoi pull --ff-only
git -C refs/notepad4 pull --ff-only
git -C refs/notepad4 submodule update --init --recursive   # 只有 wiki/ 一个子模块
git -C refs/FeatherPad pull --ff-only
git -C refs/zpad pull --ff-only
```

## 新增参考

在 `refs/` 下 `git clone --depth 1 <url> <名字>`，并补一行到上表。要追历史时在该目录 `git fetch --unshallow`（`notepad4` 已经这样补全过）。
