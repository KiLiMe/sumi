# 决策记录（ADR）

## ADR-001 界面用 mygo 的原生 widget，不用网页

**背景**：mygo 有两种界面——`ui` 包的原生控件，和 web 页。文本编辑器要的是低延迟的键盘输入、原生的文件对话框与菜单、按文件类型的高亮。

**决定**：`ui` + `ui/editor`，`Content: ui.View(...)`。

**后果**：没有 WebView，启动与输入延迟低；代价是所有界面自己画，不能复用 Web 生态。

## ADR-002 动作目录就是文案 key

**背景**：菜单标题、默认键位、文案 key 三处容易各写一遍。

**决定**：`internal/action` 里每个动作的 `ID` 同时是 `locales/*.json` 的 key；菜单从目录生成，标题走 `i18n.T(id)`。测试 `TestEveryActionHasATitle` 保证每个 id 都有文案。

**后果**：加动作 = 加一条目录 + 两条文案；少写会红。

## ADR-003 设置只在 internal/app 读写

**背景**：`store` 是纯函数，`sys` 碰 OS。若 `ui` 直接读设置，界面就有副作用，测试要真磁盘。

**决定**：`app` 读入 `store.Settings`，投影成 `ui.State` 注入；写回走 `sys.WriteSettings`（临时文件 + rename）。

**后果**：界面可无窗口测试；`deps_test.go` 守住这条线。
