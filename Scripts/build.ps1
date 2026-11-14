#Requires -Version 7.0
<#
  wt-edit 构建脚本
    pwsh .\Scripts\build.ps1            -> mygo 打包到 build\windows-amd64\wt-edit.exe（真机测试就用它）
    pwsh .\Scripts\build.ps1 -Test      -> 编译前先跑 go vet 与 go test
    pwsh .\Scripts\build.ps1 -Clean     -> 先删掉 build 目录再编译
    pwsh .\Scripts\build.ps1 -Package   -> 只出分发包：go tool mygo build -o dist
    pwsh .\Scripts\build.ps1 -Version 0.1.0
                                        -> 断言模式：mygo.json 里的版本必须是这一串（发版时对 tag 用）

  图标与版本信息由 mygo 在打包时注入（go build 带不了资源），所以本地构建的产物
  与发布版一致。产物目录由 mygo.json 的 out 决定（build\），已在 .gitignore 里。

  版本号只有一个来源：mygo.json 的 version。mygo build 把它写进 exe 的版本信息，
  打包完这里再从 exe 属性里读回来对账，对不上就报错。
#>
[CmdletBinding()]
param(
    [switch]$Clean,
    [switch]$Test,
    [switch]$Package,
    [string]$Version = ''
)

$ErrorActionPreference = 'Stop'
# The script sits in Scripts\; the repository is the directory above it, which
# go and mygo both run from.
$Root = Split-Path -Parent $PSScriptRoot
$Config = Join-Path $Root 'mygo.json'
$BuildDir = Join-Path $Root 'build'
$Exe = Join-Path $BuildDir 'windows-amd64\wt-edit.exe'

if (-not (Get-Command go.exe -ErrorAction SilentlyContinue)) {
    Write-Host '  [ERR] 找不到 go.exe，请先安装 Go 1.27+。' -ForegroundColor Red
    exit 1
}
if (-not (Test-Path -LiteralPath $Config)) {
    Write-Host "  [ERR] 找不到 $Config：版本、图标与产物名都在它里面。" -ForegroundColor Red
    exit 1
}

# 版本：mygo.json 是唯一来源，-Version 只是断言。
$target = [string](Get-Content -LiteralPath $Config -Raw | ConvertFrom-Json).version
if ($target -notmatch '^\d+\.\d+\.\d+$') {
    Write-Host "  [ERR] mygo.json 的 version 要是不带 v 的三段数字（tag 去掉 v）：'$target'。" -ForegroundColor Red
    exit 1
}
if ($Version -and $Version -ne $target) {
    Write-Host "  [ERR] 版本对不上：-Version 是 $Version，mygo.json 里是 '$target'。" -ForegroundColor Red
    exit 1
}

if ($Clean -and (Test-Path -LiteralPath $BuildDir)) {
    Remove-Item -LiteralPath $BuildDir -Recurse -Force
}

Push-Location $Root
try {
    if ($Test) {
        & go vet ./...
        if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] go vet 失败。' -ForegroundColor Red; exit $LASTEXITCODE }
        & go test ./...
        if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 测试失败。' -ForegroundColor Red; exit $LASTEXITCODE }
    }

    if ($Package) {
        & go tool mygo build -platform windows/amd64 -skip-installer -skip-dmg -o dist
        if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 打包失败。' -ForegroundColor Red; exit $LASTEXITCODE }
        $dist = Join-Path $Root 'dist\windows-amd64\wt-edit.exe'
        $fileVersion = (Get-Item -LiteralPath $dist).VersionInfo.FileVersion
        if ($fileVersion -ne $target) {
            Write-Host "  [ERR] dist 里 exe 属性中的版本是 '$fileVersion'，mygo.json 是 '$target'。" -ForegroundColor Red
            exit 1
        }
        Write-Host "  [OK] $(Join-Path $Root 'dist') v$target" -ForegroundColor Green
        return
    }

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Exe) | Out-Null

    # 正在跑的测试实例占着输出文件，Windows 会拒绝覆盖：先关掉再编译。
    $busy = @(Get-Process -Name 'wt-edit' -ErrorAction SilentlyContinue | Where-Object {
        try { $_.Path -eq $Exe } catch { $false }
    })
    if ($busy.Count -gt 0) {
        $ids = ($busy | ForEach-Object { $_.Id }) -join ', '
        Write-Host "  [ERR] 正在运行的 wt-edit.exe（PID $ids）占着输出文件：先关掉它的窗口再编译。" -ForegroundColor Red
        exit 1
    }

    # 图标与版本信息靠 mygo 打包时注入，go build 只会出一个没图标没版本号的裸 exe。
    & go tool mygo build -platform windows/amd64 -skip-installer -skip-dmg
    if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 编译失败。' -ForegroundColor Red; exit $LASTEXITCODE }
} finally {
    Pop-Location
}

$size = [math]::Round((Get-Item -LiteralPath $Exe).Length / 1MB, 2)
$fileVersion = (Get-Item -LiteralPath $Exe).VersionInfo.FileVersion
if ($fileVersion -ne $target) {
    Write-Host "  [ERR] exe 属性里的版本是 '$fileVersion'，mygo.json 是 '$target'：查有没有别的 .syso 占了资源，或者重新打包。" -ForegroundColor Red
    exit 1
}
Write-Host "  [OK] $Exe v$target ($size MB)" -ForegroundColor Green
