# AGENTS.md

## 约定

- 始终以干净、模块化的方式写代码，架构合理、职责分离。
- 不要因为是我提的需求就硬塞功能。如果找不到自然的方式实现，且你认为该重构才能让整体更干净，那就提前停下来说明。
- 代码注释用英文，文档用中文；注释解释“为什么”，不复述代码。
- 依赖方向是硬规则，由 `internal/app/deps_test.go` 用 `go list` 机械校验。新增包或改 import 时同步它的规则表，以及 `docs/代码导读.md` 的依赖图。
- 纯函数包（`internal/action`、`internal/fault`、`internal/i18n`、`internal/store`、`internal/ui`、`locales`）不 import `os`、`os/exec`、`path/filepath`；要 OS 能力时由 `internal/sys` 提供、`internal/app` 读入数据后注入。
- 文案只有一份：`locales/en.json`（原文）与 `locales/zh-Hans.json`，`go tool mygo generate` 写出 `locales/catalog_gen.go`（生成物提交）。改完 json 跑 `go tool mygo generate`，再跑 `go tool mygo i18n check`。
- 动作的 id、分组与默认键位只有一份：`internal/action`，id 同时是文案 key。菜单与默认键位都从它取名，不另拼字符串。

## 路径

见 `README.md` 的结构表与 `docs/代码导读.md`。
