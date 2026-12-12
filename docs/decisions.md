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

## ADR-004 mygo 依赖指向 KiLiMe 的 fork

**背景**：上游 `github.com/egoist/mygo` 的行尾、剪贴板、控制台各有不足；工作区里 `wt-go` 已在用 `github.com/KiLiMe/mygo` 的分支 `my-go-custom-gtk3`（同一批补丁压在上游 v0.11.1 之上；fork 里 `my-go-custom` 与它同指一个提交），用 `replace` 指过去，库与 `go tool mygo` 就来自同一处。

**决定**：`go.mod` 里 `require github.com/egoist/mygo v0.8.3` 与 `replace` 指向的 fork 提交（`v0.9.1-0.20261204082120-680cb128acef`）都和 `wt-go` 逐字一致，`go tool mygo` 的 `tool` 行同样在；import 路径不改，换版本只改 `replace` 那一行（`require` 的版本号在 `replace` 生效时只是占位，与 `wt-go` 保持一致是为了两边 diff 时能一眼看出是不是同一个）。

**后果**：`go build` / `go test` / `go tool mygo` 全走 fork；上游发了新版不会自动跟（`go mod tidy` 也不会删这条）。fork 的 `ui/editor` 逐行记行尾（`LineEnding`/`MixedLineEndings`/`SetLineEnding`，`WriteTo` 按每行原样写回），本项目只取它的 `LineEnding` 做读入时的识别，写出见 ADR-005。

## ADR-005 行尾：每个标签一个 ending，保存时整篇统一

**背景**：`ui/editor` 内部把换行统一存成 `\n`，文件原来的行尾不随文本走。混排 CRLF/LF 的文件全保留会让同一文件里两种行尾长期共存，状态栏也说不清保存后到底写成什么。

**决定**：`tab` 记两个字段——`ending`（保存时写出的行尾，全文件一致）与 `savedEnding`（盘上那份的行尾）。读入时取文件的主流行尾（`buf.LineEnding()`），Windows 上的新文件取 CR+LF；`SetLineEnding` 只改 `ending`；`ending != savedEnding` 即算改动（与 `encDirty`、`buf.Modified()` 一起构成 `modified()`）。保存时 `withEnding(text, ending)` 把 `\n` 全换成该行尾再交给 `sys.WriteText`。

**后果**：保存后行尾只有一个，状态栏（`ui.Tab.Ending`）说的就是盘上的事实；混排文件在第一次保存时被归一（用户看得见——状态栏显示的是主导行尾，且该标签已标记为有改动）。代价：混排的原始行尾不保留，要逐行保留得改用 fork 的 `WriteTo`。

## ADR-006 文件树：开合状态归 app，树只画

**背景**：FeatherPad 的 `SidePane` 是一个带遍历模型的部件，自己记哪些文件夹开着，列目录也在部件里（`getFiles`）。sumi 的 `internal/ui` 只许纯绘制、不碰文件系统（ADR-001 的 `deps_test.go` 守着），照搬就会把 OS 副作用搬进视图层。

**决定**：`internal/app/side.go` 的 `sidePane` 记 `root`、`dirs`（每个已读过文件夹的 `[]sys.DirEntry`）、`open`（哪些文件夹展开）。`rows()` 只读已经读过的条目，拼出 `ui.TreeRow` 切片；文件夹在读入 `SideRow` 时才 `sys.ListDir`，读不到就 `fault.ListDir`（`E303`）报上当行并收起。视图侧的 `internal/ui/side.go` 拿 `ui.TreeBase` 逐行画，点击与方向键开合都回流成 `Actions.Do("sideRow:<路径>")`——与菜单同一条分发路径，侧栏与菜单不会各说各话。

**后果**：目录读取有缓存，展开一个大文件夹只付一次 `ListDir`；磁盘在外部变了，要重读一次（「视图 → 刷新文件树」，见 ADR-022）。`ui.Split` 的分隔条写回 `Side.Width` 的指针，宽度随 `App` 活着，并作为设置跨启动保留（ADR-022）。

## ADR-007 会话是一个文件，不是设置里的命名列表

**背景**：FeatherPad 的会话存在 `QSettings` 的 `sessions` 组里——一个名字对一个文件清单，界面上是一个非模态对话框（`SessionDialog`：保存、打开、删除、改名、过滤）。这个名字列表只有 FeatherPad 自己认得，换个机器、换个编辑器都拿不走。

**决定**：会话是**用户自己挑位置的文件**，扩展名 `.sumisession`，内容是 `internal/session` 序列化的 JSON：`{"version": 1, "files": [...], "active": 0}`。`version` 不是 1 就拒绝（`fault.BadSession`，`E306`）——字段可能已经换了意思，猜着读比不读更坏。保存每次问路径（「文件 → 保存会话…」），打开问文件（「打开会话…」），没有“上一次的会话”这个隐式状态。路径写成绝对路径；相对路径按会话文件所在目录解析，所以把会话放在笔记旁边、整个文件夹搬走之后还能打开。

**后果**：会话可被版本管理、可被 grep、可随手发给别人；代价是没有 FeatherPad 那种“一个对话框里管所有会话”的列表，重命名和删除用文件管理器做。窗口退出时不自动记会话（FeatherPad 也不），自动恢复若要做，另开一条 ADR。

## ADR-008 侧栏与会话的失败各有码，`E3` 段按“窗口运行时”分

**背景**：侧栏读不到文件夹、会话文件读不出／写不进／版本不认识，都是用户看得见的失败，原先只有 `E301/E302`（编辑的文件）和 `E303`（文件夹）三个码。

**决定**：新增 `E304`（会话读不了）、`E305`（会话写不了）、`E306`（不是认识的会话版本）。`docs/故障排查.md` 与 `fault.Meanings` 同步加行；`internal/fault` 仍是纯函数，码只是标签。

**后果**：日志里一行就能定位是哪一类失败；再增加失败面时沿用“一个失败一个码”，不把细节堆进同一句。

## ADR-009 查找替换用 mygo 的 FindBar，字数按“字母数字下划线”数

**背景**：FeatherPad 自己写了一个替换面板（`replace.cpp`：面板、正则、区分大小写、整词、仅选区、替换/全部替换、跳转方向）。mygo 的 `ui/editor` 已经带 `ed.find`：同样的选项（`FindBar.CaseSensitive/WholeWord/Regexp/InSelection`）、替换字段、`Replace/ReplaceAll`（正则替换展开 `$1`）、计数与上/下一个，界面由 `DefaultFindBar` 画，`Find`/`FindReplace` 命令（`editor.Find`、`editor.FindReplace`）打开它。sumi 的 `internal/app/search.go` 早就在 `editorAction` 上转发这四条动作。

**决定**：不重造替换面板——重造一个只会比 `DefaultFindBar` 少功能。要改它的样子时用 `editor.State.RenderFindBar` 覆盖（可以调 `DefaultFindBar` 再包一层），不新起一套状态。字数则在 `internal/ui/status.go` 的 `countWords` 里数：一段字母／数字／下划线（`unicode.IsLetter || IsDigit || '_'`）是一个词，其余字符都分隔；中文没有空格，一段连续汉字算一个词，与 FeatherPad 的 `documentWords` 取向一致但规则更简单。

**后果**：替换功能的边界就是 mygo 的边界（没有 FeatherPad 的“反向查找”按钮和“全部替换前先问”）；字数与字符数一样受 `ui.CountLimit`（1 MB）限制，超过就显示 `…`，等后台计数。后台计数已实现（见 ADR-011）：`App.countStats` 在文本停稳 250 ms 后，用 `ui.CountText` 在别的 goroutine 里走一遍，把“每行起始字节、每行之前的字符数、总词数”交给状态栏；状态栏于是用 `TextStats` 的 `CharsTo` / `CharsBetween` / `WordsIn` 取数，只对选区本身走路。

## ADR-010 外部修改检测：记“戳”，回到前台时问

**背景**：FeatherPad 在窗口重新激活时比对文件的修改时间（`document.cpp` 的 `checkModified` / `checkRemoved`），自己写过的戳会先更新，所以不会把自己的保存当成别人的改动。sumi 有后台载入（`openLater`/`fill`）与原子写（临时文件 + rename），保存后 inode 会变，只靠 inode 或只靠 mtime 都可能误判。

**决定**：`internal/sys` 给一个 `Stamp{Size, Written int64}` 与 `sys.Stat`，`tab.stamp` 在“读到文件”“写完文件”“从磁盘重读”三处各记一次；`App.CheckDisk` 在 `win.OnFocus` 时逐一比对，戳不同就按标签有没有改动分别问：「重新读取 / 不动」（无改动，默认重新读），「保留我的 / 重新读取」（有改动，默认保留，重新读取按钮标为破坏性）。戳在问之前就更新，同一个问题不会因为窗口再回前台而问第二遍。文件不见了只报一次（`fileGone`），戳清空。保存前还有 `confirmOverwrite`：目标路径就是标签自己的路径、且磁盘上的戳变了，就先问「覆盖 / 取消」，默认取消。

**后果**：外部改动不会被静默盖掉，也不会被静默读进来；代价是每次窗口回到前台都要对每个有路径的标签 `stat` 一次（几十个标签可忽略）。只比 `size + mtime`：同一秒内、同样长度的改写可能漏检——要更严就得哈希全文，那与“回到前台立刻有反应”冲突。文件被删后标签仍在、正文仍是用户的，只是状态栏说它已不在磁盘上。「文件 → 从磁盘重新读取」（`Ctrl+R`，`app.ReloadFile`）是同一件事按用户的意思做一次：同样先问有改动的标签，同样调 `app.reload`，所以不必等窗口再回前台。

## ADR-011 大文件的计数在后台走一遍，取数用行表

**背景**：`ui.CountLimit`（1 MB）以上的文件里，状态栏原本把字符数、选中、字数都显示成 `…`：逐字的走路不能放在每帧的绘制里。大文件又是最需要“我在哪一行、选了多少”的时候。

**决定**：`internal/app/count.go` 的 `App.countStats`（每帧在 `App.state()` 里调）看每个标签的 `buf.Version()`：文本没变、已经数过、正在数，都直接返回；变了就记下这个版本、`time.AfterFunc(250ms)` 后回到主线程，文本仍是这个版本才取一份 `buf.String()`，在 goroutine 里跑 `ui.CountText`，结果回主线程存进 `tab.stats`（带 `statsVer`）。`ui.CountText` 一次遍历产出三样东西：`Starts`（每行起始字节）、`Chars`（每行之前的字符数）、`Words`（总词数）；状态栏用 `CharsTo`（二分找行 + 只数光标所在行的一段）、`CharsBetween`、`WordsIn`（只数选区）取数，于是光标移动、选择都是 O(行内字符) 而不是 O(文件)。

**后果**：大文件的计数在一次 250 ms 的停顿后出现，之后打字时显示的是上一次的数（可能少一两个词），停稳后再更新；这是有意的取舍——每次按键都数会让状态栏在 10 MB 文件上卡顿。代价是每个大文件标签在内存里多一张行表（每行两个 int，20 MB / 40 万行约 6 MB），标签关掉就随 `tab` 一起没了。行走在别的 goroutine 前，先把文本 `String()` 出来一份，`editor.Buffer` 只在主线程上碰。

## ADR-012 退出时自己记一份会话，下次启动接着上次

**背景**：ADR-007 决定了“会话是用户挑位置的文件”，并说“窗口退出时不自动记会话，自动恢复若要做，另开一条 ADR”。plan P1 里那条还没做的正是「会话恢复：上次打开的标签与光标位置」。

**决定**：另写一份**窗口自己的**会话，路径是设置目录下的 `last.sumisession`（`internal/app/lastsession.go` 的 `lastSessionFile`，`sys.ConfigDir` + `last.` + `sessionExt`）。
- 写：`win.OnClose`（`App.onClose`）里先 `confirmQuit`（有改动的标签合计一次问「不保存直接关 / 取消」，取消就 `e.PreventDefault`），再 `saveLastSession`。设置项 `resumeSession`（默认 true）关掉后既不写也不读；窗口里没有带路径的标签时删掉旧文件，免得下次启动打开用户已经关掉的标签。
- 读：`Run` 里 `restoreLastSession`，只在没有命令行文件参数时走；打开失败与“文件已不在”都只在状态栏／日志说，不弹对话框（用户没点名要这个文件）。`loadSession(path, quiet)` 分出这条静音路径。
- 光标：会话格式升到 **version 2**，`files` 从字符串数组变成 `{"path": ..., "caret": ...}`，`caret` 是字节偏移，`omitempty`。`session.File.UnmarshalJSON` 同时接受 version 1 的裸字符串路径，所以旧会话照旧能开，只是光标在文件开头；`Parse` 接受 1 与 2，写出的永远是 2。恢复时 `SetSelections` 会把越界的偏移夹到文本末尾。
- 编码与语法：格式后来升到 **version 3**（ADR-023），`files` 多了 `encoding` 与 `language` 两个 `omitempty` 字段；`Parse` 接受 1、2、3，写出的永远是 3。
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
- 消息仍是 `Do` 的一条 id：`setting:<字段>[:<方向>]`——方向给数字与选择，开关没有方向（按一下就是翻过来）。纯函数 `changeSettings` 做改动并夹范围，返回“变了没有”，没变就不写盘（走到范围头再按箭头不会每次都重写文件）。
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

## ADR-017 Linux 回到 GTK 3

**背景**：mygo 1.0 的保留式 UI 只提供 GTK 4.14+ 的 Linux 后端，`libgtk-4.so.1` 是硬编码；目标环境仍以 GTK 3 为主。1.0 的迁移涉及 31 个 sumi 文件与整层 `ui.Signal` API，不是能靠编译开关回退的依赖升级。

**决定**：fork 的 `my-go-custom-gtk3` 回到 mygo 1.0 之前的 `680cb128`（GTK 3 + 同一批自有提交）；sumi 回到 `30a1fac^` 的即时模式 UI，更新依赖 pin，并把之后仍适用的字体、INI、项目主页、标签省略与文件关联补回来。字体选择在旧设置页上用 `SettingChoice` 的左右箭头，而不是 1.0 的下拉。

**后果**：Linux 只需 GTK 3（原生 UI 不加载 WebKitGTK 4.1）；代价是失去 1.0 的保留式 UI 与 GTK 4 的 Vulkan 渲染路径。以后若再迁 1.0，需要重做这次回退，而不是改一行依赖。

## ADR-018 字体家族只作用于编辑器

**背景**：编辑器可以有自己的一套等宽字体；但 Linux 的菜单是 GTK 原生控件，标签栏、状态栏和设置页由 mygo 自绘，两者都不该被编辑器字体牵着走。若把编辑器字体同时套到 UI 和菜单，既无法可靠覆盖原生菜单，也会让系统控件的尺寸与焦点行为变得不可预测。

**决定**：`settings.json` 增加 `fontFamily`，默认 `""` 表示系统等宽字体。设置页用左右箭头在已安装的等宽字体间切换（旧设置页只有 `SettingChoice`，没有 1.0 的下拉），首项是「系统等宽字体」。该字段只写 `editor.State.Font.Family`，不改菜单、标签栏、状态栏或设置页自身的字体。字体缺失或未安装时交给文本引擎回退。

**后果**：与 zpad、FeatherPad 的做法一致：字体家族是编辑器设置，UI 字体跟系统。原生菜单的字体仍由 GTK 的 `gtk-font-name` 决定；要统一菜单字体得改系统字体或把主菜单改成窗口内自绘。选择不含 CJK 字形的字体时，中文仍会回退到 CJK 字体，这是字体覆盖范围的问题，不是设置失效。

## ADR-019 INI 由 sumi 自己认

**背景**：mygo 把 `.ini`、`.cfg`、`.conf`、`.properties` 都归到 TOML：TOML 与它们共享 `[table]` 和 `key=value`，但 INI 还用 `;`、`!` 注释，用 `:` 赋值，`@` 表示默认值。notepad4 的 `lexINI` 走 Scintilla 的 Properties lexer，正是为这些写法准备的。

**决定**：新增 `internal/languages`，在 mygo 的语言表上加一个 INI 语言；`ForText` 与 `Named` 先认 INI，认不到再交给 mygo。认 `.ini`、`.inf`、`.reg`、`.properties`、`.editorconfig`、`.gitconfig`。词法按 LexProps：行首的 `;`/`#`/`!` 是注释，`[` 开头是节，第一个 `=`/`:` 前是键，`@` 是默认值，值里空白后的 `;`/`#`/`!` 才是行尾注释。

**后果**：状态栏、语言菜单和手动切换都多出 INI；`.cfg`/`.conf` 仍按 TOML 处理，Markdown 围栏里的 `ini` 也仍走 mygo。INI 的规则不跟着 mygo 升级走，需要时得在这里同步。

## ADR-020 便携模式：exe 旁存在 data 目录

**背景**：wt-go 的实现已经证明了一个简单的约定：exe 同目录存在 `data` 目录时，设置、日志和窗口状态都收进 `data/`，整个文件夹复制即可带走；没有 `data` 时仍用系统的用户配置目录。sumi 的构建脚本本来就会在安装目录准备 `data/`，但 `sys.ConfigDir` 一直只认 `os.UserConfigDir()`。

**决定**：沿用同一个约定。`internal/sys` 的 `PortableConfigDir` 在 exe 旁存在名为 `data` 的目录时返回 `data/config`；`ConfigDir` 用它，否则用 `os.UserConfigDir()/sumi`。`app.Run` 在 mygo 读取自己的路径之前调用 `mygo.App.SetPath(mygo.PathUserData, dir)`，让界面语言、窗口位置和最近文件也落在 `data/config`。发布包的 `resources/data/README.txt` 让 `data` 目录随包存在；`--install` 保留原有 `data/config`，第一次安装时从旧的 `~/.config/sumi` 复制设置与会话。

**后果**：解压即用的副本是真正便携的；安装版也可以把 `data` 删掉回到系统配置目录。单实例锁仍在运行时目录，由同一用户的两个便携副本共享，这一点与 wt-go 相同。

## ADR-021 打不开的文件：靠内容判断，靠一句问话放行

**背景**：Dolphin 的右键项对 `all/allfiles` 生效，压缩包、图片、可执行文件也会走进 `open`；而 MIME 与扩展名都不可靠（`go.mod` 在共享 MIME 库里是 `audio/x-mod`）。`refs/` 下五个参考项目没有一个按 MIME 挡文件：zpad、FeatherPad、Mayoi 都是读开头几 KB，见到 `0x00` 就当二进制，靠上限与拒绝纪律兜住其余情况。

**决定**：`open` 里加两道判断，阈值都是常量，不进设置。一是 `maxOpenBytes`（200 MB，与 zpad 同值）：超过就只说一句「太大，没打开」，不读盘。二是 `codec.LooksBinary` 前 8 KB（`sys.ReadHead` 取，先看 UTF-16/32 的 BOM，那里的 `0x00` 合法）：像二进制的弹一问「仍要打开吗」，默认按钮是取消，答是就按文本打开（坏字节显示成 `�`）。这一问走 `a.ask` 新增的 `loss=false`：它不是「会丢东西」的问句，「打开」不该被标成破坏性按钮。`ask` 顺带多了一个 `App.dialog` 字段做测试缝，`Run` 里指向 `mygo.Dialog.Message`。

**后果**：`7z` 之类不再开出一屏替换字符，也不会悄悄吃掉 1 GB 内存；`confirmClose`、退出确认、覆盖确认这些问句第一次能写测试（此前一条都没有）。代价是每打开一个二进制文件要点一下，会话里记着二进制文件时启动也会问一句；BOM 缺失的 UTF-16 本来就读不了，现在会被这一问挡在门外，而不是显示成乱码。

## ADR-022 侧栏宽度记进设置，刷新是重读已展开的文件夹

**背景**：ADR-006 落地时留了两处“以后再说”：分隔条把宽度写回 `Side.Width` 的指针，宽度只活在 `App` 里，重启就回到 220；磁盘上的文件夹被别的程序改了，要收起再展开才看得到。

**决定**：
- `settings.json` 加 `sideWidth`（默认 220，范围 120–800，`store.Validate` 夹回并记 `E202`）。`App.state()` 每帧把 `a.side.width` 四舍五入后写进 `a.settings.SideWidth` 并记“脏”，写盘只在关窗时一次（`onClose`）——拖一下写一次 `settings.json` 是每个像素一次磁盘写。侧栏第一次出现时以 `settings.SideWidth` 为初始宽度。
- 「视图 → 刷新文件树」（F5）把 `root` 与每个已展开的文件夹重新 `sys.ListDir` 一遍，按路径排序（父目录先读）；读不到的那个按展开失败的老规矩收起并报 `E303`。

**后果**：宽度跨启动保留，并且跟着既有的“改设置就写整份文件”走（改字号、自动换行时也会把当前宽度一并写下）；强杀进程会丢掉这一次的宽度，与“会话只在退出时写”是同一个口径。刷新是整棵树重读，展开很多层时一次列很多目录，但那是用户点名要的。仍然不监听 `fsnotify`：常驻的文件监控不值得为一个侧栏加上。

## ADR-023 会话记的是文件本身说不出来的东西

**背景**：`last.sumisession` 到 version 2 只记路径与光标。可标签上还有两样是重建不出来的：状态栏能改的编码（`t.enc`，与 `t.encDirty` 一起构成“保存会改字节”的改动），以及用户在「语法高亮」菜单或状态栏里手动选的语法（`t.langChosen`）。文件里既没有 “this is GB18030” 这样的标记，也没有 “treat it as Go”。

**决定**：格式升到 **version 3**，`session.File` 加 `encoding` 与 `language`（都是 `omitempty`），`Parse` 接受 1、2、3，写出的永远是 3。
- `encoding` 每个标签都写：它要么就是文件自己的编码，要么是用户改的那个，写下来都比重新猜准。
- `language` 只在 `langChosen` 时写：没手动选过的一律空着，让文件名与内容在下次打开时照旧说话——把探测结果写死进会话，等于把一次探测变成永久决定。
- 恢复时 `restoreTab` 把两样都放回去：编码与探测到的不同就同时置 `encDirty`（保存会改字节，标签照实显示“有改动”，退出时也会问），语法走 `tab.setLanguage`（长行不高的那种标签照样只记名字）。
- **不记正文，也不记待保存的行尾转换**：关窗时已经问过“有改动没保存，仍要退出吗”，用户答“丢”的东西不该在下次启动时变回来。`ending` 因此不写。

**后果**：改了编码或手动选过语法的标签在原样回来，代价是会话文件多了两个字段、`internal/session` 多认一个版本（有单测：v3 往返、v2 读出来没有这两样、未知编码名不被采信）。手改会话文件时写一个这个版本没有的编码名，恢复时按文件自己的编码来，不按那串字：比猜一个靠谱，也不至于让一次手滑把标签写坏。

## ADR-024 未保存的正文：恢复副本、保存前备份、定时保存

**背景**：代码导读待办第 2 条。`last.sumisession` 只记路径、光标、编码与手动语法（ADR-012、ADR-023），**正文一律不存**；保存是临时文件 + rename 的原子写，写完旧内容就没了。所以崩溃、强杀、断电之后，以及“不保存直接关”之后，没保存的字一个不剩。三处参考各做了一半：

- **FeatherPad**：定时把有改动的标签**直接存回原文件**（分钟级，默认关，存时不提示）。
- **notepad4**：自动保存按秒，既能覆盖原文件，也能写进 `AutoSave/` 里的带时间戳副本；退出时还有“是否留一份 backup”。
- **zpad**：`drafts/` + `index.json`，未保存的正文按“停 1 秒、连续打字每 5 秒”写恢复副本；下次启动**不弹框**，按 id 或路径把副本贴回会话的标签，会话没覆盖到的另开标签；保存、关闭、丢弃时删副本。`keepUnsaved` 默认开。

**决定**：三件事分开，三个设置，各自能关；没有一件改掉“按了保存才写原文件”这条规矩。

### 1. 恢复副本 `keepUnsaved`（bool，默认**开**）

- **位置**：`ConfigDir()/drafts/`（便携模式跟着 `data/config/` 走，ADR-020 的口径），一个 `index.json` 加每个副本一个文件。
- **副本内容 = 按下 Ctrl+S 会写出的字节**：同一编码（`codec.Encode`）、同一行尾（`withEnding`）、原子写（`sys.WriteWhole`）。于是 `cat`/`grep` 能直接看，恢复只要一次 `sys.ReadText`，不必二次转码。
- **条目**：`{id, path, encoding, ending, language, langChosen, size, modTime, savedAt}`。`language` 只记手动选过的（与 ADR-023 同一口径）；`size`/`modTime` 是副本生成时文件的 `sys.Stamp`。
- **何时写**：文本变了之后 1 秒（停手才抄），连续打字时每 5 秒至少一次。用 `time.AfterFunc` + `mygo.RunOnMain`（与 ADR-011 的后台计数同一套），不引入 ticker。只抄有改动、有正文的标签；**跳过只读标签，以及正文超过 `loadLimit`（4 MB）的标签**——每秒抄一遍 20 MB，是拿内存与 CPU 换一场本来就不常见的崩溃。
- **何时删**：保存成功、关标签（含“不保存直接关”）、`Ctrl+R` 重读、文本重新与盘上一致、`keepUnsaved` 关掉（清空整个目录）。
- **启动恢复**：`restoreLastSession` 开完标签后按路径贴副本。贴法是 `buf.Set(text)` 而不是 `Reset`，所以标签照实显示“已修改”；编码、行尾、手动语法一并放回。会话没覆盖到的副本（无标题标签、上次会话没记到的）按 `savedAt` 排在后面另开标签。**不弹对话框**，状态栏说一句“恢复了 N 处没保存的改动”。
- **关窗仍然问**（ADR-012 的收获不动）：答“不保存直接关”就删副本——用户已经说了丢；崩掉/强杀来不及答，副本还在，下次启动自己回来。
- **窗口关着时文件被别的程序改过**：副本照样贴回去，随后 `CheckDisk` / `confirmOverwrite`（ADR-010）会问“覆盖还是取消”，不为这件事另造一套冲突界面。

### 2. 保存前备份 `backupOnSave`（bool，默认**关**）

- 写文件前把盘上那份复制成同目录的 `<path>.bak`（覆盖上一份）；目标不存在就跳过；复制失败只记日志，不阻止保存。
- 默认关：它会在用户的文件夹里放文件。VS Code 与 FeatherPad 都不放，notepad4 的带时间戳多份备份也不做——文件会堆起来，一份 `.bak` 已经够回答“刚才那份长什么样”。
- 代价写在这里：存一个 100 MB 的文件会再读一遍、写一遍 100 MB；这就是这个设置本身，默认关着。

### 3. 定时保存 `autoSaveMinutes`（int，0 = 关，默认 **0**，范围 0–60）

- 到点把有改动、有路径的标签按普通保存写回；无标题的、写不进去的跳过。
- **不弹框、状态栏也不说话**（定时器在用户没看着的时候弹一句只会吓人），失败进日志。
- 文件的 `sys.Stamp` 显示被别的程序改过时**跳过**：自动写盘不该在用户背后盖掉别人的改动，而 `confirmOverwrite` 那个问句在定时器里问不了。

### 失败码与落点

- `E308` 恢复副本写不了、`E309` 恢复副本读不了（索引坏了也算）。都在 E3 段：都发生在窗口运行时。`docs/故障排查.md` 与 `fault.Meanings` 同步加行。
- 代码：`internal/draft`（纯：索引的解析、序列化、清理，像 `internal/store`）、`internal/sys`（目录、原子写、读字节）、`internal/app/drafts.go`（何时抄、贴回、删）、`internal/store`（三个字段）、设置页（三行，`TestThePageNamesEveryField` 跟着改）。
- 分三段做，一段一个提交：**P1 恢复副本**（本 ADR 的主体，`E308/E309` 也在这段）、**P2 保存前备份**、**P3 定时保存**。

**不做**：

- **`.swp` 锁文件与冲突合并**：单实例锁（ADR-016）已经让一个用户只有一个窗口，两个窗口编辑同一文件不在这个编辑器的目标里。
- **notepad4 的“AutoSave 文件夹 + 带时间戳副本 + 启动时问一句”**：恢复副本已经覆盖“崩溃不丢”，再问一句就是替用户做决定。
- **副本写成 UTF-8、把编码记在索引里**（zpad 的做法）：写成保存时会写的字节，恢复时少一次转码，副本本身也能直接看。
- **恢复时弹对话框**：启动时弹窗会把“上次没保存的东西”变成一次审批。
- **fsnotify 一类常驻监控**：与 ADR-022 同一口径，不为这件事加一个常驻的文件观察者。

**后果**：默认开着恢复副本，意味着配置目录里多一个 `drafts/`（便携副本会把它一起带走）；关窗的问句、保存的路径、原子写都不变。崩溃之后下次启动会多出若干“已修改”的标签与一句话，用户据此决定保存还是丢弃。4 MB 以上的未保存正文仍只在内存里，关窗照样要问——这是唯一没被副本兜住的口子，也是刻意的。
**落地状态**：三段都已实现。

- **P1 恢复副本**：`internal/draft` + `internal/app/drafts.go` + `sys.DraftsDir`/`ClearDrafts`，失败码 `E308/E309`，设置 `keepUnsaved`，`drafts/` 的布局与恢复口径见 `docs/配置参考.md`。实现时定下的几处细节：副本在主线程写（停手之后那一次，最多一帧的代价，换来没有 goroutine 与版本竞态）；`draftWanted` 里也问了设置，所以关掉之后连“想抄”都不成立；恢复顺序是先会话后副本，副本能贴进会话已经开好的标签。
- **P2 保存前备份**：`sys.CopyFile`（流式复制，与 `WriteText` 同一个临时文件 + rename 的原子写）在 `save` 写盘前把旧内容复制成 `<path>.bak`，失败码 `E310`；复制失败只记日志，保存照做。设置 `backupOnSave`，默认关（ADR 的理由不变）。
- **P3 定时保存**：`internal/app/autosave.go` 的 `armAutoSave` 用一个 `time.AfterFunc` 链（不引 ticker），到点 `autoSave` 把有改动、有文件的标签按普通保存写回；写之前先问 `fileMoved`（`confirmOverwrite` 现在也用它），被别的程序改过的文件跳过而不是问一句——定时器里没有问句的位置。设置 `autoSaveMinutes`（0–60，0 = 关）。另加一条 `fileGone`：文件被删掉时也跳过，定时器不该把用户删掉的文件写回来。

## ADR-025 查找词与缩放跟着标签走

**背景**：代码导读待办第 1 条「为每个标签分别记住查找词和缩放」。现在两样都是窗口的：

- 查找面板整个窗口一个（`ui.SearchPanel`），`p.query` 是窗口的：切标签时 `Follow` 把窗口的查找词塞进新标签，于是翻回上一个标签，词已经被换掉；一个标签里改过的词，别的标签也跟着变。
- 缩放直接改 `settings.json` 的 `fontSize`（`setFontSize` → `settingsChanged`），放大一个标签等于放大全部，而且重启之后还是那个大小。状态栏的百分比以 13 DIP 为 100%（`zoomBase`），所以把字号设成 15 的人看到的是 115%。

**决定**：

1. **查找词按标签记**。`editor.State` 本来就每个标签一份 `FindQuery`，sumi 之前每次都用窗口那一份把它盖掉。现在 `SearchPanel.attach` 的词一律取自标签自己（`state.FindQuery().Text`），选项（区分大小写、整词、正则）仍是窗口的——那是「怎么找」，不是「找什么」。
   - 一个从没搜过的标签打开查找时字段是空的：这是「每个文件找的东西不同」的直接结果。想沿用上一个词，历史下拉里有（历史仍是窗口的，见 ADR-009 的口径）。
   - 替换文本不做成每标签一份：它与查找词历史成对，跨文件复用是常态。
2. **缩放按标签记**：`tab.zoom`（百分比，`0` 与 `100` 都是「设置里的字号」）。正文的字号 = `settings.fontSize × zoom/100`，夹在 6–48。
   - `settings.fontSize` 回到它本来的意思：**100% 的字号**。状态栏的百分比从此说的是这个标签的缩放，不再是「相对 13 的比值」（`zoomBase` 与 `zoomPercent` 随之下岗）。
   - `ZoomIn`/`ZoomOut` 每次 10%，`ResetZoom` 回 100%；状态栏那四档（80/100/125/150）照旧，只是作用在当前标签。
   - 缩放**不写 `settings.json`**：它是视图状态，跟标签走。改设置页的字号会按新的基数重算每个标签的字号（缩放比例不动）。
   - 缩放存进会话（**version 4**，`zoom`，`omitempty`，100 不写）：与编码、语法一样，是文件本身说不出来的东西（ADR-023 的口径）。无标题标签的缩放不跨启动保留——会话只记有路径的标签。
   - 缩放的上下限由字号能显示的范围推出来（`MinFontSize/fontSize` 到 `MaxFontSize/fontSize`），免得百分比说一个正文没有的大小。

**后果**：翻标签不再丢各自的查找词，代价是从没搜过的标签打开查找时字段是空的（历史还在下拉里）；缩放从「一个设置」变成「每个标签的视图状态」，不再随设置持久化，而是随会话回来，超过上限的按下不再有效（状态栏不会显示一个正文没有的百分比）。`apply` 每帧不再只是把设置抄进去：字号要按标签的缩放算，所以字号这一项从 `pref.apply` 挪到了 `App.apply` 的最后一步。

**落地状态**：两段都已实现。查找词那段是 `SearchPanel.attach` 的一处改写（词取自标签的 `FindQuery().Text`，选项与历史仍是窗口的）；缩放那段新增 `internal/app/zoom.go`（`tab.zoom`、`fontSize`、`clampZoom`），`pref.apply` 只管字体家族、字号在 `App.apply` 最后按标签算，状态栏的百分比从 `State.Zoom` 挪到 `ui.Tab.Zoom`，会话升到 **version 4**（`zoom`，100 不写）。缩放的上下限按字号能显示的范围向外取整，再由 `fontSize` 夹一次，所以 `Ctrl+-` 按到底正好停在 6 DIP、状态栏的百分比也不会说一个正文没有的大小。
