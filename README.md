# sumi

用 Go + Viva 写的原生桌面文本编辑器：多标签、按文件类型语法高亮、文件树侧栏、查找替换、命令面板。

## 快速启动

```sh
git clone https://github.com/KiLiMe/sumi.git && cd sumi
./Scripts/build.sh
./build/linux-amd64/sumi
```

Windows 把后两步换成 `pwsh ./Scripts/build.ps1` 与 `.\build\windows-amd64\sumi.exe`。

Linux 上 Viva 走 GTK 3 外壳（`viva.toml` 的 `-tags vivagtk`）以原生方式绘制；需要系统装有 GTK 3。sumi 不使用网页窗口。

发布包是便携的：解压后 exe 旁的 `data/` 存在时，设置与会话写在 `data/config/`；删掉 `data/` 则回到用户配置目录。

## 依赖版本

| 依赖 | 版本 |
| --- | --- |
| Go | 1.27.3（`go.mod`） |
| github.com/vivaui/viva | v0.7.1（`go.mod`；构建打包用 `go tool viva`） |
| golang.org/x/text | v0.44.0 |
| GTK 3（Linux 运行与构建 `vivagtk`） | 系统提供 |
| PowerShell（Windows 构建脚本） | 7.0+（`Scripts/build.ps1` 的 `#Requires`） |

## 许可

[MIT](LICENSE) © 2026 KiLiMe。
