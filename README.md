# sumi

用 Go + Viva 写的原生桌面文本编辑器：多标签、按文件类型语法高亮、文件树侧栏、查找替换、命令面板。

## 快速启动

```sh
git clone https://github.com/KiLiMe/sumi.git && cd sumi
./Scripts/build.sh
./build/linux-amd64/sumi
```

Windows 把后两步换成 `pwsh ./Scripts/build.ps1` 与 `.\build\windows-amd64\sumi.exe`。

发布包是便携的：解压后 exe 旁的 `data/` 存在时，设置与会话写在 `data/config/`；删掉 `data/` 则回到用户配置目录。

## 依赖版本

| 依赖 | 版本 |
| --- | --- |
| Go | 1.27.3（`go.mod`） |
| github.com/vivaui/viva | [KiLiMe/viva 的 sumi 分支](https://github.com/KiLiMe/viva/tree/sumi)，`go.mod` 通过 `replace` 锁定到 [f58487d7e265](https://github.com/KiLiMe/viva/commit/f58487d7e265)，构建与打包使用 `go tool viva` |
| golang.org/x/text | v0.44.0 |
| PowerShell（Windows 构建脚本） | 7.0+（`Scripts/build.ps1` 的 `#Requires`） |

## 许可

[MIT](LICENSE) © 2026 KiLiMe。
