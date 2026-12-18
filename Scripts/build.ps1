#Requires -Version 7.0
<#
  sumi 构建脚本（Viva）
    pwsh .\Scripts\build.ps1            -> viva build 到 build\windows-amd64\sumi.exe
    pwsh .\Scripts\build.ps1 -Test      -> 编译前先跑 go vet 与 go test
    pwsh .\Scripts\build.ps1 -Clean     -> 先删掉 build 目录再编译
    pwsh .\Scripts\build.ps1 -Package   -> 只出分发包到 dist\
    pwsh .\Scripts\build.ps1 -Version 0.1.0
                                        -> 断言模式：viva.toml 里的版本必须是这一串

  版本号只有一个来源：viva.toml 的 [app] version。构建与打包都走 go.mod 的
  tool 行锁定的 `go tool viva`。
#>
[CmdletBinding()]
param(
    [switch]$Clean,
    [switch]$Test,
    [switch]$Package,
    [string]$Version = ''
)

$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent $PSScriptRoot
$Config = Join-Path $Root 'viva.toml'
$BuildDir = Join-Path $Root 'build'
$Exe = Join-Path $BuildDir 'windows-amd64\sumi.exe'

if (-not (Get-Command go.exe -ErrorAction SilentlyContinue)) {
    Write-Host '  [ERR] 找不到 go.exe，请先安装 Go 1.26+。' -ForegroundColor Red
    exit 1
}
if (-not (Test-Path -LiteralPath $Config)) {
    Write-Host "  [ERR] 找不到 $Config：版本、应用标识与图标都在它里面。" -ForegroundColor Red
    exit 1
}

# 版本：viva.toml 的 [app] 段是唯一来源，-Version 只是断言。
$target = ''
$inApp = $false
foreach ($line in Get-Content -LiteralPath $Config) {
    if ($line -match '^\[') {
        $inApp = ($line.Trim() -eq '[app]')
        continue
    }
    if ($inApp -and $line -match '^\s*version\s*=\s*"([^"]+)"') {
        $target = $Matches[1]
        break
    }
}
if ($target -notmatch '^\d+\.\d+\.\d+$') {
    Write-Host "  [ERR] viva.toml 的 version 要是不带 v 的三段数字（tag 去掉 v）：'$target'。" -ForegroundColor Red
    exit 1
}
if ($Version -and $Version -ne $target) {
    Write-Host "  [ERR] 版本对不上：-Version 是 $Version，viva.toml 里是 '$target'。" -ForegroundColor Red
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
        & go tool viva package --target windows --arch amd64 --format nsis,zip -o (Join-Path $Root 'dist')
        if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 打包失败。' -ForegroundColor Red; exit $LASTEXITCODE }
        Write-Host "  [OK] $(Join-Path $Root 'dist') v$target" -ForegroundColor Green
        return
    }

    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Exe) | Out-Null

    # 正在跑的测试实例占着输出文件，Windows 会拒绝覆盖：先关掉再编译。
    $busy = @(Get-Process -Name 'sumi' -ErrorAction SilentlyContinue | Where-Object {
        try { $_.Path -eq $Exe } catch { $false }
    })
    if ($busy.Count -gt 0) {
        $ids = ($busy | ForEach-Object { $_.Id }) -join ', '
        Write-Host "  [ERR] 正在运行的 sumi.exe（PID $ids）占着输出文件：先关掉它的窗口再编译。" -ForegroundColor Red
        exit 1
    }

    & go tool viva build --target windows --arch amd64 -o $Exe
    if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 编译失败。' -ForegroundColor Red; exit $LASTEXITCODE }
} finally {
    Pop-Location
}

$size = [math]::Round((Get-Item -LiteralPath $Exe).Length / 1MB, 2)
Write-Host "  [OK] $Exe v$target ($size MB)" -ForegroundColor Green
