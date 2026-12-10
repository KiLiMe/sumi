# sumi

用 Go + mygo 写的原生桌面文本编辑器：多标签、按文件类型语法高亮、文件树侧栏。

## 快速启动

```sh
git clone https://github.com/KiLiMe/sumi.git && cd sumi
./Scripts/build.sh
./build/linux-amd64/sumi
```

Windows 把后两步换成 `pwsh ./Scripts/build.ps1` 与 `.\build\windows-amd64\sumi.exe`。

## 依赖版本

| 依赖 | 版本 |
| --- | --- |
| Go | 1.27.3（`go.mod`） |
| github.com/KiLiMe/mygo（mygo fork，1.0 保留式 `ui`） | v0.9.1-0.20261210023149-4db6a2e4afdc |
| golang.org/x/text | v0.43.0 |
| PowerShell（Windows 构建脚本） | 7.0+（`Scripts/build.ps1` 的 `#Requires`） |

## 许可

[MIT](LICENSE) © 2026 KiLiMe。
