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

**决定**：`app` 读入 `store.Settings`，在动作里 `publish()` 成 `internal/ui` 的 `Model`——一组信号（标签、当前标签、消息、主题、侧栏、设置页、命令面板）——再交给视图跟随；写回走 `sys.WriteSettings`（临时文件 + rename）。

**后果**：界面可无窗口测试；`deps_test.go` 守住这条线。

## ADR-004 mygo 依赖指向 KiLiMe 的 fork

**背景**：上游 `github.com/egoist/mygo` 的行尾、剪贴板、控制台各有不足；工作区里 `wt-go` 已在用 `github.com/KiLiMe/mygo` 的分支 `my-go-custom`（同一批补丁压在上游之上），用 `replace` 指过去，库与 `go tool mygo` 就来自同一处。

**决定**：`go.mod` 里 `require github.com/egoist/mygo v0.8.3` 是占位，`replace` 指向 fork 的 `my-go-custom` 分支（上游 `v1.0.0-beta.10` 之上的伪版本），`go tool mygo` 的 `tool` 行同样在；import 路径不改，换版本只改 `replace` 那一行（分支每次 rebase 都换伪版本，见 ADR-017）。

**后果**：`go build` / `go test` / `go tool mygo` 全走 fork；上游发了新版不会自动跟（`go mod tidy` 也不会删这条）。fork 的 `ui/editor` 逐行记行尾（`LineEnding`/`MixedLineEndings`/`SetLineEnding`，`WriteTo` 按每行原样写回），本项目只取它的 `LineEnding` 做读入时的识别，写出见 ADR-005。

## ADR-005 行尾：每个标签一个 ending，保存时整篇统一

**背景**：`ui/editor` 内部把换行统一存成 `\n`，文件原来的行尾不随文本走。混排 CRLF/LF 的文件全保留会让同一文件里两种行尾长期共存，状态栏也说不清保存后到底写成什么。

**决定**：`tab` 记两个字段——`ending`（保存时写出的行尾，全文件一致）与 `savedEnding`（盘上那份的行尾）。读入时取文件的主流行尾（`buf.LineEnding()`），Windows 上的新文件取 CR+LF；`SetLineEnding` 只改 `ending`；`ending != savedEnding` 即算改动（与 `encDirty`、`buf.Modified()` 一起构成 `modified()`）。保存时 `withEnding(text, ending)` 把 `\n` 全换成该行尾再交给 `sys.WriteText`。

**后果**：保存后行尾只有一个，状态栏（`ui.Tab.Ending`）说的就是盘上的事实；混排文件在第一次保存时被归一（用户看得见——状态栏显示的是主导行尾，且该标签已标记为有改动）。代价：混排的原始行尾不保留，要逐行保留得改用 fork 的 `WriteTo`。

## ADR-006 文件树：开合状态归 app，树只画

**背景**：FeatherPad 的 `SidePane` 是一个带遍历模型的部件，自己记哪些文件夹开着，列目录也在部件里（`getFiles`）。sumi 的 `internal/ui` 只许纯绘制、不碰文件系统（ADR-001 的 `deps_test.go` 守着），照搬就会把 OS 副作用搬进视图层。

**决定**：`internal/app/side.go` 的 `sidePane` 记 `root`、`dirs`（每个已读过文件夹的 `[]sys.DirEntry`）与树自己的 `Expanded` 集合（哪些文件夹展开）。`roots()` / `children()` 只读已经读过的条目，列出 `ui.TreeRow`；文件夹在第一次展开时读 `sys.ListDir`，读不到就 `fault.ListDir`（`E303`）报上当行并收起。视图侧的 `internal/ui/side.go` 用 `ui.TreeBase` 的 roots/children/Expanded 画真树：引擎的开合写 `Expanded`，`ui.Watch` 听到新键就回调 `Side.Read` 读目录，读到的行写回 `Roots` 信号；点击回流成 `Actions.Do("sideRow:<路径>")`——与菜单同一条分发路径，侧栏与菜单不会各说各话。

**后果**：目录读取有缓存，展开一个大文件夹只付一次 `ListDir`；磁盘在外部变了，要收起再展开才看得到（刷新按钮以后再说）。`ui.Split` 的分隔条写 `Side.Width` 信号，拖宽的宽度随 `App` 活着，但不进 `settings.json`（见 plan：宽度持久化待定）。

## ADR-007 会话是一个文件，不是设置里的命名列表

**背景**：FeatherPad 的会话存在 `QSettings` 的 `sessions` 组里——一个名字对一个文件清单，界面上是一个非模态对话框（`SessionDialog`：保存、打开、删除、改名、过滤）。这个名字列表只有 FeatherPad 自己认得，换个机器、换个编辑器都拿不走。

**决定**：会话是**用户自己挑位置的文件**，扩展名 `.sumisession`，内容是 `internal/session` 序列化的 JSON：`{"version": 1, "files": [...], "active": 0}`。`version` 不是 1 就拒绝（`fault.BadSession`，`E306`）——字段可能已经换了意思，猜着读比不读更坏。保存每次问路径（「文件 → 保存会话…」），打开问文件（「打开会话…」），没有“上一次的会话”这个隐式状态。路径写成绝对路径；相对路径按会话文件所在目录解析，所以把会话放在笔记旁边、整个文件夹搬走之后还能打开。

**后果**：会话可被版本管理、可被 grep、可随手发给别人；代价是没有 FeatherPad 那种“一个对话框里管所有会话”的列表，重命名和删除用文件管理器做。窗口退出时不自动记会话（FeatherPad 也不），自动恢复若要做，另开一条 ADR。

## ADR-008 侧栏与会话的失败各有码，`E3` 段按“窗口运行时”分

**背景**：侧栏读不到文件夹、会话文件读不出／写不进／版本不认识，都是用户看得见的失败，原先只有 `E301/E302`（编辑的文件）和 `E303`（文件夹）三个码。

**决定**：新增 `E304`（会话读不了）、`E305`（会话写不了）、`E306`（不是认识的会话版本）。`docs/故障排查.md` 与 `fault.Meanings` 同步加行；`internal/fault` 仍是纯函数，码只是标签。

**后果**：日志里一行就能定位是哪一类失败；再增加失败面时沿用“一个失败一个码”，不把细节堆进同一句。

## ADR-009 查找替换用 mygo 的 FindBar，字数按“字母数字下划线”数

**背景**：FeatherPad 自己写了一个替换面板（`replace.cpp`：面板、正则、区分大小写、整词、仅选区、替换/全部替换、跳转方向）。mygo 的 `ui/editor` 已经带 `ed.find`：同样的选项（`FindBar.CaseSensitive/WholeWord/Regexp/InSelection`）、替换字段、`Replace/ReplaceAll`（正则替换展开 `$1`）、计数与上/下一个，界面由 `DefaultFindBar` 画，`Find`/`FindReplace` 命令（`editor.Find`、`editor.FindReplace`）打开它。sumi 的 `internal/app/search.go` 早就在 `runEditor` 上转发这四条动作。

**决定**：不重造替换面板——重造一个只会比 `DefaultFindBar` 少功能。要改它的样子时用 `editor.State.RenderFindBar` 覆盖，不新起一套状态：`SearchPanel.Bind` 把编辑器的 bar 收成 0×0 的透明块，留下 `*editor.FindBar`；面板自己的查询、替换、选项是信号，经 `ui.Watch` 推给 bar 的信号，bar 的 `Status`/`Invalid` 直接绑回面板。1.0 的 bar 只在打开时由视图构造一次，所以面板在捕获到 bar 后用 `Post` 重建一次，并在跟随另一个标签时用同一个 `gen` 信号重建。字数则在 `internal/ui/status.go` 的 `countWords` 里数：一段字母／数字／下划线（`unicode.IsLetter || IsDigit || '_'`）是一个词，其余字符都分隔；中文没有空格，一段连续汉字算一个词，与 FeatherPad 的 `documentWords` 取向一致但规则更简单。

**后果**：替换功能的边界就是 mygo 的边界（没有 FeatherPad 的“反向查找”按钮和“全部替换前先问”）；字数与字符数一样受 `ui.CountLimit`（1 MB）限制，超过就显示 `…`，等后台计数。后台计数已实现（见 ADR-011）：`App.countStats` 在文本停稳 250 ms 后，用 `ui.CountText` 在别的 goroutine 里走一遍，把“每行起始字节、每行之前的字符数、总词数”交给状态栏；状态栏于是用 `TextStats` 的 `CharsTo` / `CharsBetween` / `WordsIn` 取数，只对选区本身走路。

## ADR-010 外部修改检测：记“戳”，回到前台时问

**背景**：FeatherPad 在窗口重新激活时比对文件的修改时间（`document.cpp` 的 `checkModified` / `checkRemoved`），自己写过的戳会先更新，所以不会把自己的保存当成别人的改动。sumi 有后台载入（`openLater`/`fill`）与原子写（临时文件 + rename），保存后 inode 会变，只靠 inode 或只靠 mtime 都可能误判。

**决定**：`internal/sys` 给一个 `Stamp{Size, Written int64}` 与 `sys.Stat`，`tab.stamp` 在“读到文件”“写完文件”“从磁盘重读”三处各记一次；`App.CheckDisk` 在 `win.OnFocus` 时逐一比对，戳不同就按标签有没有改动分别问：「重新读取 / 不动」（无改动，默认重新读），「保留我的 / 重新读取」（有改动，默认保留，重新读取按钮标为破坏性）。戳在问之前就更新，同一个问题不会因为窗口再回前台而问第二遍。文件不见了只报一次（`fileGone`），戳清空。保存前还有 `confirmOverwrite`：目标路径就是标签自己的路径、且磁盘上的戳变了，就先问「覆盖 / 取消」，默认取消。

**后果**：外部改动不会被静默盖掉，也不会被静默读进来；代价是每次窗口回到前台都要对每个有路径的标签 `stat` 一次（几十个标签可忽略）。只比 `size + mtime`：同一秒内、同样长度的改写可能漏检——要更严就得哈希全文，那与“回到前台立刻有反应”冲突。文件被删后标签仍在、正文仍是用户的，只是状态栏说它已不在磁盘上。「文件 → 从磁盘重新读取」（`Ctrl+R`，`app.ReloadFile`）是同一件事按用户的意思做一次：同样先问有改动的标签，同样调 `app.reload`，所以不必等窗口再回前台。

## ADR-011 大文件的计数在后台走一遍，取数用行表

**背景**：`ui.CountLimit`（1 MB）以上的文件里，状态栏原本把字符数、选中、字数都显示成 `…`：逐字的走路不能放在每帧的绘制里。大文件又是最需要“我在哪一行、选了多少”的时候。

**决定**：`internal/app/count.go` 的 `App.maybeCount` 看每个标签的 `buf.Version()`，由标签行的 `ui.Watch`（`ui.Tab.Touch`）在版本变化时调：文本没变、已经数过、正在数，都直接返回；变了就记下这个版本、`time.AfterFunc(250ms)` 后回到主线程，文本仍是这个版本才取一份 `buf.String()`，在 goroutine 里跑 `ui.CountText`，结果回主线程存进 `tab.stats`（带 `statsVer`）。`ui.CountText` 一次遍历产出三样东西：`Starts`（每行起始字节）、`Chars`（每行之前的字符数）、`Words`（总词数）；状态栏用 `CharsTo`（二分找行 + 只数光标所在行的一段）、`CharsBetween`、`WordsIn`（只数选区）取数，于是光标移动、选择都是 O(行内字符) 而不是 O(文件)。

**后果**：大文件的计数在一次 250 ms 的停顿后出现，之后打字时显示的是上一次的数（可能少一两个词），停稳后再更新；这是有意的取舍——每次按键都数会让状态栏在 10 MB 文件上卡顿。代价是每个大文件标签在内存里多一张行表（每行两个 int，20 MB / 40 万行约 6 MB），标签关掉就随 `tab` 一起没了。行走在别的 goroutine 前，先把文本 `String()` 出来一份，`editor.Buffer` 只在主线程上碰。

## ADR-012 退出时自己记一份会话，下次启动接着上次

**背景**：ADR-007 决定了“会话是用户挑位置的文件”，并说“窗口退出时不自动记会话，自动恢复若要做，另开一条 ADR”。plan P1 里那条还没做的正是「会话恢复：上次打开的标签与光标位置」。

**决定**：另写一份**窗口自己的**会话，路径是设置目录下的 `last.sumisession`（`internal/app/lastsession.go` 的 `lastSessionFile`，`sys.ConfigDir` + `last.` + `sessionExt`）。
- 写：`win.OnClose`（`App.onClose`）里先 `confirmQuit`（有改动的标签合计一次问「不保存直接关 / 取消」，取消就 `e.PreventDefault`），再 `saveLastSession`。设置项 `resumeSession`（默认 true）关掉后既不写也不读；窗口里没有带路径的标签时删掉旧文件，免得下次启动打开用户已经关掉的标签。
- 读：`Run` 里 `restoreLastSession`，只在没有命令行文件参数时走；打开失败与“文件已不在”都只在状态栏／日志说，不弹对话框（用户没点名要这个文件）。`loadSession(path, quiet)` 分出这条静音路径。
- 光标：会话格式升到 **version 2**，`files` 从字符串数组变成 `{"path": ..., "caret": ...}`，`caret` 是字节偏移，`omitempty`。`session.File.UnmarshalJSON` 同时接受 version 1 的裸字符串路径，所以旧会话照旧能开，只是光标在文件开头；`Parse` 接受 1 与 2，写出的永远是 2。恢复时 `SetSelections` 会把越界的偏移夹到文本末尾。
- 写文件仍是“先写临时文件再 rename”（`sys.WriteWhole`），失败只进日志：窗口正在关，不值得为一个自己记的文件弹框。

**后果**：启动即回到上次的标签与光标，代价是设置目录里多一个可被 grep／可手改的会话文件，并且它会被每次退出覆盖——想留住的布局要用「文件 → 保存会话…」（ADR-007）另存一份。`resumeSession` 是第一条“不是外观”的设置项，`docs/配置参考.md` 同步加行。关窗时问“有未保存的改动”是这条例外带出来的收获：在此之前关窗会直接丢掉改动。

## ADR-013 大文件：只有“填进去”和“第一次跳到底”碰主线程

**背景**：plan P2 的「大文件（>10 MB）的打开与滚动」是唯一一条说“慢”而不是“缺功能”的项。mygo 的 `ui/editor` 用 rope 存文本、只给视口里的行做排版，理论上帧的成本与文件大小无关；要检查的是这件事在 sumi 的接法里是否成立（`openLater` 的 goroutine、`fill` 的整篇 `Reset`、状态栏的 `TextStats`）。

**决定**：不加新路径，只把它量出来并守住。量法是 `internal/app/bench_large_test.go` 里的四个基准（`BenchmarkLargeFrame` / `LargeEdit` / `LargeScrollToEnd` / `LargeOpen`），20 MB 的文本按 60 列一行造，帧走 `ui.NewTester` 的真窗口布局：

| 项 | 1 MB | 20 MB |
| --- | --- | --- |
| 一帧（1200×800） | 0.50 ms | 0.50 ms |
| 改一个字符 + 一帧 | 1.06 ms | 1.10 ms |
| 读盘 + 解码（`sys.ReadText`，后台） | —— | 6.4 ms |
| 填进标签（`fill` 里的 `buf.Reset`，主线程） | 15 ms | 31 ms |
| 数一遍（`ui.CountText`，后台） | 33 ms | 66 ms |
| `Ctrl+End`（第一次，主线程） | —— | 35 ms |

两条门槛因此保留原值：`loadLimit`（4 MB）以上走 `openLater`，空标签先出现、正文在后台读好再填；`ui.CountLimit`（1 MB）以上走 `countStats` 的后台计数。两者都是“超过才切”，小于门槛的文件同步读、同步数，省掉一次空标签的闪烁。

**后果**：滚动、打字、光标移动、选区计数都不随文件变大（帧 0.50 ms 三个大小一样：只排版视口里的行）。主线程上还剩两处成本：`fill` 里的整篇 `Reset`（20 MB 31 ms，约两帧）与第一次 `Ctrl+End` 时 rope 建行索引的 35 ms——都在“用户刚打开一个大文件”那一刻，可以接受；50 MB 以上 `fill` 会到 ~150 ms，有明显停顿，要再快就得让 mygo 提供一个能在线程里构造好再换上的 `Buffer`（现在 `editor.State` 建好之后再换 `Buffer` 不安全，内部 `view.text` 还握着旧的 rope）。已测：`fill` 不做的话每次打开要额外 6 ms 读盘在 UI 线程上，所以后台读这一步是值得的。

## ADR-014 设置是一页，不是一串对话框

**背景**：plan P2 的「设置页（图形界面，写 `settings.json`）」之前，改字号靠缩放动作，改其余六项得手编 `settings.json`。mygo 的 `Dialog` 只有系统原生的打开/保存/消息框，没有表单控件；做一个“设置对话框”要么一页里嵌 WebView 表单，要么在窗口里自己画。

**决定**：在窗口里自己画一页（`internal/ui/settings.go` + `internal/app/settingspage.go`），由「编辑 → 首选项…」（`Ctrl+,`）打开，盖在编辑区上（35% 黑的一层，下面照旧画，所以改字号当场可见）。
- 一页一行：字号、行距、制表宽度（`−`/`+` 两个箭头）、外观、界面语言（`◂`/`▸` 轮转，首尾相接）、自动换行、启动时恢复标签（整行可点）。页脚写 `settings.json` 的完整路径，免得用户找不到文件。
- 消息只有三种，仍是 `Do` 的一条 id：`settingStep:<字段>:<方向>`、`settingChoose:<字段>:<方向>`、`settingToggle:<字段>`；纯函数 `changeSettings` 做改动并夹范围，返回“变了没有”，没变就不写盘（走到范围头再按箭头不会每次都重写文件）。
- 改了立刻生效并写整份 `settings.json`，没有“确定/取消”：与 FeatherPad 的偏好页一致，页脚的「完成」发的还是 `preferences` 本身（同一个动作开与关）。
- 界面语言变了就 `mygo.App.SetLocale` + 重建菜单，就地切；语言列表来自目录（`i18n.Languages()`，`""` 是“跟随系统”），不提供目录里没有的语言。
- 行距按 0.1 步进、四舍五入到十分位，否则 `float32` 会写出 `1.5999999`。

**后果**：六个字段有了图形入口，`settings.json` 仍可手改（设置页是最新的写入者，手改的内容在下次改设置页时被整份覆盖）。`store.Validate` 的注释里“设置页与日志说同一句话”现在名副其实。开关类不画成拨动控件而是“开/关”的圆角字牌：mygo 的 checkbox 会把整行撑成系统控件的样子，与这张卡片不一致。

## ADR-015 命令面板：一个不会过期的列表，加一个纯的匹配包

**背景**：plan 的 P2 最后一项「命令面板（模糊搜索菜单项与符号）」。菜单已有 41 条动作、每条都有 id 与默认键；标签里的「符号」此前没有概念——编辑器不带 LSP，也没有工程视图。

**决定**：
- 两条来源，一个列表（`palette.Item`）：`action.All` 的每条动作（标题用 `i18n.T(id)`，右侧小字是默认键，mac 上把 `CmdOrCtrl` 写成 `Cmd`），然后是当前标签的符号（`internal/symbols`：Go 的 `func`/`type`/`var`/`const`，方法写成 `Type.Method`；Markdown 的 `#` 到 `######` 标题）。符号只读**当前标签的文本**，不扫目录、不建索引：这个编辑器没有“工程”这个概念，跨文件跳转得先有它。
- 符号在**打开面板那一刻**现算（`paletteItems` 每次打开重建），不缓存：一次 Go 解析 6 KB 约 0.18 ms，18 KB 的 Markdown 约 0.008 ms；到 1 MB 的 Go 文件约 30 ms，是这一帧能接受的账。`symbols.SizeLimit` 因此是 1 MB——更大的文件是拿来搜的，不是拿来列目录的。
- 匹配（`internal/palette`，纯包）：查询按空格切词，每个词都要在标题里**从词首**开始匹配（`wordAt`：开头、空格、`-:/()` 之后、驼峰处），全部命中才算命中；再把词连起来对“去掉空格标点后的标题”做一次前缀匹配，所以 `newfile`、`savefile` 也认。排序：起点越早越好，起点相同短的在前。不用子序列模糊匹配（fzf 那样）：41 条命令的列表里，前缀匹配的结果可预测，不需要用户学一套打分规则。
- 上限：`palette.Limit` 200 条（查询为空时也只给 200 条，别的靠打字缩小），`symbols.Limit` 500 条。菜单项占住前 48 条，符号只填剩下的位置（`openPalette` 里的 `room`）：一个符号再多的文件也不能把某条命令挤出列表——这件事原本靠“48 正好小于 50”凑巧成立，加上视图与格式菜单的新动作之后就漏了（见 `TestALongTextKeepsTheCommands`）。
- 面板是窗口里的一层（`internal/ui/palette.go`），不是系统对话框：Enter 运行、Esc 关、`↑↓` 走一格、`PgUp/PgDn` 走一屏，选中项超出卡片就滚动；行可以点（`palettePick:<序号>`），点行与按 Enter 走同一条路。键在输入框的 `OnTextKey` 里先截，所以 `↑↓` 不会把光标挪到行首。
- 运行：`palette.Pick` → 命令项直接 `a.Do(id)`，符号项 `t.st.GoTo(editor.Pos{Line: n})`。动作自己的键位不变，`Ctrl+Shift+P` 只是另一条入口。

**后果**：面板里的每条命令都自动跟着菜单走（`action.All` 是唯一来源，加一条动作不必再动面板），符号只覆盖当前标签、只覆盖两种语言，其余标签/语言列不出东西。面板打开时的那一帧多花一次符号解析，`Enter` 之后立刻关掉再运行，所以命令的效果不会盖在面板下看不见。

## ADR-016 单实例：第二次启动把文件交给已在开的窗口

**背景**：双击一个文本文件时，系统按注册的打开方式起一个进程。没有单实例锁时，这会是**第二个窗口**——用户看得见两份标签、两个会话文件在抢 `last.sumisession`，而且第二个窗口退出时会用自己的标签覆盖第一个的会话。mygo 给出 `App.RequestSingleInstanceLock`（第一个实例返回 true，后来的实例把 `os.Args[1:]` 与工作目录交给第一个，然后返回 false）与 `App.OnSecondInstance`；文件参数本来就由 `deliverArgs` 交给 `OnOpenFile`，sumi 在 `Run` 里注册的 `a.open(path)` 收得到。

**决定**：`Run` 的第一件事是 `mygo.App.RequestSingleInstanceLock()`，拿不到就直接返回（那个进程的活已经交给第一个实例了）。第二个实例注册 `OnSecondInstance`：只把窗口 `Restore` + `Focus`，不自己解析参数——打开文件是 mygo 的 `fileArgs` 与 sumi 的 `OnOpenFile` 的活，同一份代码也为“把文件拖到图标上”“`sumi a.txt`”服务，写两遍只会两份行为。相对路径按转发时的工作目录解析，这也是 mygo 做的。

**后果**：一个用户一个窗口，第二次双击是把文件加进已有窗口的标签里并把它提到前面，会话文件只有一个写者。代价：`mygo dev` 的热重载与测试里的并行启动也走这把锁，mygo 自己为这两者留了口子（`MYGO_GENERATE`、dev 的日志分支），所以调试时不会卡住；如果锁文件所在目录不可写（比如只读的 HOME），mygo 记一行日志并当作拿到锁，编辑器照常开两个窗口——那比拒绝启动好。

## ADR-017 界面迁到 mygo 1.0：保留式引擎与信号

**背景**：mygo 1.0 把 `ui` 从即时模式换成保留式 + 信号：视图只运行一次，组件不再收 `*ui.Context`，样式搬到 `style` 属性，`Pressed()`/`Hovered()`/`Clicked()` 这类每帧查询没了。sumi 的 `internal/ui` 原本是“每帧重读一份 `ui.State` 再画一遍”，`internal/app.state()` 每帧投影一次，状态栏甚至每帧数一遍字数。继续用旧写法只能把整棵树塞进一个 `Dynamic` 每帧重建，那会丢焦点、丢滚动，也把引擎的优势扔了。

**决定**：
- `internal/ui` 的 `State` 快照换成 `Model`：`Tabs`/`Active`/`Message`/`Zoom`/`Encodings`/`Theme`/`Side`/`Settings`/`Palette` 各是一个信号。`internal/app` 的动作用完照旧改自己的字段，然后调 `publish()` 把状态写进信号；`redraw()` = `publish()` + `Invalidate()`，`refresh()` 再多一次重建菜单。
- 视图只建一次：结构变化用 `ui.Show`/`ui.For`/`ui.Dynamic`，字与颜色用绑定（`ui.Text(func() string)`、`s.TextColor(func() s.Color)`）；鼠标下的外观改用 `s.Hover`/`s.Pressed`/`s.FocusVisible`，标签上的 `×`/`•` 由 `OnHover` 信号决定。
- 编辑器：`editorOf` 是当前标签的 `editor.State` 的 memo，切标签时 `Dynamic` 重建编辑器并 `AutoFocus`；编辑、光标、选区由编辑器自己的信号驱动，状态栏的每个格子绑定读 `Version()`/`CursorPos()`/`Selections()`，跟随编辑。
- `ui.Tab` 带 `Modified func() bool`（标签上的 `•`）与 `Touch func()`（版本变化时让 `App.maybeCount` 启动大文件计数），取代每帧调 `countStats`。
- 侧栏是真树：`Side.Roots`/`children`/`Expanded`，引擎写 `Expanded`，`ui.Watch` 听到新键就 `Side.Read` 读目录并把行写回 `Roots`。
- 查找替换：面板把编辑器的 `FindBar` 收成 0×0 的透明块并留下它，面板的信号经 `ui.Watch` 推给 bar，bar 的 `Status`/`Invalid` 直接绑回面板；捕获到 bar 后 `Post` 重建一次面板，跟随标签时用同一个 `gen` 信号重建。
- 主题仍是两个 `*ui.Theme`，`ui.Effect` 跟着 `Theme` 信号与系统明暗 `SetTheme`；界面颜色用 `s.Palette.*`。`editor.State` 的字段（字体、行高、Tab、换行、行号、空白、语言）改完必须 `Refresh()`。
- 迁移工具：mygo 的 `internal/uimigrate` 机械改掉了 12 个文件（69 个扫描、71 条 TODO），其余按依赖自底向上手改；`gofmt`/`go vet`/`go test` 全过。

**后果**：窗口只在状态变化时重建，打字不再触碰整棵树；`Model` 与信号住在一个包里，视图里读信号只能在绑定里（`mygo vet` 与 `Tester.Untracked()` 会报），测试里读状态改成读 `a.view.*` 信号。代价是与 1.0 的形态绑死：`editor.State` 改成“先改字段再 `Refresh`”，`FindBar` 的信号只在编辑器画过一次之后才有，面板因此有一次 `Post` 重建；真机验收仍要人工过一遍（标签、文件树、菜单、查找替换、命令面板、设置页、会话、字数、大文件）。
