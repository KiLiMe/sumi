# 迁移 sumi 到 mygo 1.0（历史文档）

> 2026-12-11：项目已回到 GTK 3，见 `docs/decisions.md` 的 ADR-017。本文只留作迁移记录。

> 写给接手的 AI/开发者。本文只讲「把 sumi 从 mygo 0.9 迁到 mygo 1.0」这一件事，
> 现状、阻塞点、工具、步骤、验证、回滚都在这里。读完即可开工。

## 一、现状

| 项目 | 位置 | 状态 |
| --- | --- | --- |
| mygo fork | `/mnt/data/Sou/Go/mygo`，分支 `my-go-custom` | HEAD `4db6a2e4a`，基底上游 `6817913d`（2026-12-10），已 push 到 `origin` |
| sumi | `/mnt/data/Sou/Go/sumi` | pin `v0.9.1-0.20261204082120-680cb128acef`（2026-12-04），`go build ./...`、`go test ./...`、`go vet ./...` 全过 |

sumi 的 `go.mod` 用 replace 指向该 fork：

```
replace github.com/egoist/mygo => github.com/KiLiMe/mygo v0.9.1-0.20261204082120-680cb128acef
```

fork 上 25 个自有补丁（terminal/ConPTY、Windows 顶边框、剪贴板等）已 rebase 到上游最新，
位于 `6817913d` 之上；`scripts/sync-upstream.sh` 是再同步的入口，每次 rebase 后 hash 全变。

## 二、为什么停在 12-04 的 pin

把 pin 改到 `4db6a2e4a`（12-10）后 `go build ./...` 直接失败。根因是上游这次换代：

```
b3f534cba ui 1.0: the retained engine
```

mygo 的界面层从**即时模式**换成**保留式 + 信号**：组件不再收 `*ui.Context`，
颜色与样式搬进 `style` 包，`Pressed()`/`Hovered()` 这类即时查询没了，`ui/headless.go` 被删除。
这不是版本升级，是框架换代，sumi 的 31 个文件、175 行含 `ui.` 的调用都要跟着改。

## 三、API 对照（实测，来自真实编译错误）

| 旧写法（0.9） | 新写法（1.0） |
| --- | --- |
| `ui.Box(c)` / `ui.Column(c)` / `ui.Overlay(c, ...)` | `ui.Box()` / `ui.Column()` / `ui.Overlay(...)`：组件构造函数不再收 `*ui.Context` |
| `ui.Hex("#ffffff")` | `style.Hex("#ffffff")` |
| `ui.Color` | `style.Color` |
| `ui.RGBA(...)` | `style.RGBA(...)` |
| `ui.CursorPointer` 等光标 | `style.CursorPointer`（`style.CursorShape`） |
| `ui.Theme` 的字段赋值（`t.Background = ...`） | 字段类型变 `style.Color`，赋值语义不变 |
| `b.Pressed` / `b.Hovered` | 没了：改用信号与 `OnClick` 等处理器 |
| 依赖状态的 `if` / `for` | 改为信号驱动的 `ui.Dynamic` / 保留式节点 |
| `ui.Style(...)` 链式属性 | `style.Xxx(...)` 属性（`style.Overlay` 等），即 `Attrs` |

同一次换代还改了两处与 sumi 无关但接手时要知道的点：

- `ui.KeyEvent` 取代旧的输入事件流，指针事件走 `ptrEvent`（小写字段 `ev.x/ev.y/ev.kind`），
  常量是 `ui.PointerPress/PointerMove/PointerRelease`；键盘走 `OnKey`、`KeyReleased`、
  `ui.TextClient`（`InsertText`/`Compose`）、`Command(name)`、`OnScroll`。
- 测试 API 变了：`ui.NewTester(func(){...}, w, h)`，光标断言用 `style.CursorShape`，
  `tt.KeyRelease(0, ui.KeyX)` / `tt.KeyPress` / `tt.KeyRepeat`。

## 四、迁移工具

mygo 自带 `internal/uimigrate`（不是 CLI，是库）：

- `uimigrate.File(filename, src)` / `uimigrate.Files(map[string][]byte)` → `Result{Source, Changed, Notes}`
- `Notes` 是留给人工的清单：`"行号: 要做什么"`，等价于源码里的 `// TODO(mygo 1.0): …`
- 另有一个 CLI `internal/uimigrate/cmd/styleattrs`，只负责 `ui.Style` → `style` 属性那一层

`internal/uimigrate` 是 internal 包，**只能从 mygo 仓库内部调用**。做法是临时在 mygo 里放一个
小程序跑一遍，把 `Result.Source` 写回 sumi：

```go
// /mnt/data/Sou/Go/mygo/tmp_migr_check/main.go，跑完删掉
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo/internal/uimigrate"
)

func main() {
	root := os.Args[1]
	sources := map[string][]byte{}
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		sources[rel] = b
		return nil
	})
	results, err := uimigrate.Files(sources)
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	var names []string
	for f := range results {
		names = append(names, f)
	}
	sort.Strings(names)
	for _, f := range names {
		r := results[f]
		if r.Changed {
			os.WriteFile(filepath.Join(root, f), r.Source, 0o644) // dry-run 时注释掉
			fmt.Printf("%s: rewritten, %d notes\n", f, len(r.Notes))
		}
	}
}
```

```sh
cd /mnt/data/Sou/Go/mygo && go run ./tmp_migr_check /mnt/data/Sou/Go/sumi/internal
```

**注意**：只传 `sumi/internal` 这类真实 Go 目录。`sumi/refs/` 是参考项目源码，
里面混着故意写成非 Go 语法的样本（`refs/notepad4/tools/lang/Go.go`），传进去会直接报语法错。

### dry-run 实测结果（12-04 → 12-10，只跑 `sumi/internal`）

```
files 69, rewritten 12, notes 71, TODO comments 71
```

| 文件 | 待人工处理的 TODO |
| --- | --- |
| `internal/ui/search.go` | 20 |
| `internal/ui/settings.go` | 14 |
| `internal/ui/status.go` | 11 |
| `internal/ui/tabs.go` | 8 |
| `internal/ui/palette.go` | 5 |
| `internal/ui/toolbar.go` | 4 |
| `internal/ui/side.go` | 3 |
| `internal/ui/ui.go` | 2 |
| `internal/ui/fluent.go` | 2 |
| `internal/app/search.go` | 2 |

## 五、建议步骤

1. 在 sumi 建分支：`git switch -c migrate/ui-1.0`。
2. 改 pin 到目标 commit（当前最新是 `4db6a2e4a`，写成
   `v0.9.1-0.20261210023149-4db6a2e4afdc`），`GOWORK=off go mod tidy`。
   mygo 若又同步了上游，用 `go list -m github.com/KiLiMe/mygo@my-go-custom` 取当前伪版本。
3. 跑上文的工具，把 `sumi/internal` 下的源码写回。
4. 按依赖方向自底向上清 TODO：`fluent.go` → `status.go` → `tabs.go` → `side.go`
   → `toolbar.go` → `palette.go` → `settings.go` → `search.go` → `ui.go` → `app/*`。
   每清完一个包就跑一次 `go build ./...`，避免错误堆叠。
5. 图标与主题这类纯样式改动可先跑 `styleattrs`：
   ```sh
   cd /mnt/data/Sou/Go/mygo && go run ./internal/uimigrate/cmd/styleattrs /mnt/data/Sou/Go/sumi
   ```
6. 全部编译通过后跑测试与真机构建（见下节）。

**预期形态变化**：`internal/ui/` 里会多出信号（`ui.NewSignal`）与 `ui.Dynamic`，
`internal/app/` 的状态读取从「每帧直接读字段」变成「读信号」。
改完不要为了少改而把引擎特性绕回去——本项目约定见 `AGENTS.md`：找不到自然写法就停下来说明。

## 六、验证

```sh
cd /mnt/data/Sou/Go/sumi
go build ./...
go test ./...
go vet ./...
./Scripts/build.sh          # 出 build/linux-amd64/sumi，真机看界面
./Scripts/build.sh --install  # 装到 ~/.local/opt/sumi + 菜单项
```

真机需要逐项过一遍：标签增删与切换、语法高亮、文件树、菜单与快捷键、查找替换、
命令面板、设置页、会话恢复、状态栏字数统计、大文件（>4 MB）打开。

### 两个已知的「假失败」

- `gofmt -l .` 会报 `refs/notepad4/tools/lang/Go.go`：参考项目里的伪 Go 文件，不是本项目的代码。
- mygo 仓库自身有 5 个测试在本机恒失败（字体度量差异，上游 `6817913d` 同样失败）：
  `ui` 的 `TestScaledTextGrowsWithScale`、`TestSpanPaddingAndRadius`、`TestSpanBaselineShift`、
  `TestTableRowHeight`、`TestTableRows`；另有 `cmd/mygo/TestGoCommandCGO`、
  `internal/gpu/vulkan` 的 3 个、`internal/nativelib/TestModuleRootRelative`、
  `internal/text/TestRegisterAppFontReachesSystemsNewMakes`。判断「是谁的错」时先在上游跑一遍对照。

## 七、回滚

- sumi：`git checkout go.mod go.sum`，或把 replace 改回
  `v0.9.1-0.20261204082120-680cb128acef`，然后 `GOWORK=off go mod tidy`。
- mygo：`tag backup/before-sync-20261210` 指向同步前的 `680cb128`。
  回退远程分支要用 `git push --force-with-lease origin my-go-custom`（rebase 已改写过历史）。

## 八、别踩的坑

- **`go.mod` 的 `tool` 与 `replace` 必须同源**：`go tool mygo` 与库都来自 fork，
  只改 replace 会让打包脚本与库版本错位。
- **`refs/` 不要碰**：参考实现，不参与构建，也不该被迁移或格式化。
- **伪版本不是语义版本**：fork 的 `my-go-custom` 每次 rebase 都换 hash，
  `v0.9.1-0.20261xxx-yyyy` 里的 `v0.9.1` 只是 base，不代表版本级别。
- **迁移后 `.mygo-files` 清单**：`Scripts/build.sh --install` 依赖产物旁的安装清单，
  改完构建再装，别把旧产物目录混进来。
