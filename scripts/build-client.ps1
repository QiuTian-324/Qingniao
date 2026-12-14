# 构建桌面客户端：前端 → 打包进 exe
# 用法：powershell -ExecutionPolicy Bypass -File .\scripts\build-client.ps1
$ErrorActionPreference = 'Stop'

$Root = Split-Path -Parent $PSScriptRoot
if (-not $Root) { $Root = 'D:\Dev\Projects\IM' }

$Frontend = Join-Path $Root 'client\frontend'
$Client   = Join-Path $Root 'client'

Write-Host '[1/2] 构建前端 ...' -ForegroundColor Cyan
Push-Location $Frontend
if (-not (Test-Path 'node_modules')) {
    npm install --no-audit --no-fund
}
npm run build
Pop-Location

Write-Host '[2/2] 编译 Wails 客户端 ...' -ForegroundColor Cyan
Push-Location $Client
New-Item -ItemType Directory -Force -Path 'bin' | Out-Null
# Wails 必须带 build tags，否则运行时会提示 "will not build without the correct build tags"
go build -tags "desktop,production" -o bin/IMOffice.exe .
Pop-Location

$exe = Join-Path $Client 'bin\IMOffice.exe'
if (Test-Path $exe) {
    $size = [math]::Round((Get-Item $exe).Length / 1MB, 1)
    Write-Host "完成：$exe（$size MB）" -ForegroundColor Green
} else {
    Write-Host '构建失败：未生成 exe' -ForegroundColor Red
    exit 1
}
