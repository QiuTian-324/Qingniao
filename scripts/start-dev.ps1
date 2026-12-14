# 一键启动本地开发环境：MySQL → Redis → 后端 → 桌面客户端
# 用法：powershell -ExecutionPolicy Bypass -File .\scripts\start-dev.ps1
$ErrorActionPreference = 'Stop'

$Root      = Split-Path -Parent $PSScriptRoot
if (-not $Root) { $Root = 'D:\Dev\Projects\IM' }

$MySQLHome = 'D:\Dev\SDK\mysql'
$RedisHome = 'D:\Dev\SDK\redis'
$ServerDir = Join-Path $Root 'server'
$ClientExe = Join-Path $Root 'client\bin\IMOffice.exe'

function Test-Port([int]$Port) {
    $client = New-Object System.Net.Sockets.TcpClient
    try {
        $client.Connect('127.0.0.1', $Port)
        return $true
    } catch {
        return $false
    } finally {
        $client.Dispose()
    }
}

Write-Host '[1/4] MySQL ...' -ForegroundColor Cyan
if (Test-Path $MySQLHome) {
    if (Test-Port 3306) {
        Write-Host '      已在运行 (3306)' -ForegroundColor DarkGray
    } else {
        Start-Process -FilePath (Join-Path $MySQLHome 'bin\mysqld.exe') `
            -ArgumentList "--defaults-file=$MySQLHome\my.ini" -WindowStyle Hidden
        for ($i = 0; $i -lt 20 -and -not (Test-Port 3306); $i++) { Start-Sleep -Milliseconds 500 }
        Write-Host '      已启动' -ForegroundColor Green
    }
} else {
    Write-Host '      未找到 MySQL 目录，跳过' -ForegroundColor Yellow
}

Write-Host '[2/4] Redis ...' -ForegroundColor Cyan
if (Test-Path $RedisHome) {
    if (Test-Port 6379) {
        Write-Host '      已在运行 (6379)' -ForegroundColor DarkGray
    } else {
        # 注意：msys 版 redis 必须用相对配置路径，绝对路径会被错误转换
        Start-Process -FilePath (Join-Path $RedisHome 'redis-server.exe') `
            -ArgumentList 'redis.windows.conf' -WorkingDirectory $RedisHome -WindowStyle Hidden
        for ($i = 0; $i -lt 20 -and -not (Test-Port 6379); $i++) { Start-Sleep -Milliseconds 500 }
        Write-Host '      已启动' -ForegroundColor Green
    }
} else {
    Write-Host '      未找到 Redis 目录，跳过' -ForegroundColor Yellow
}

Write-Host '[3/4] 后端服务 ...' -ForegroundColor Cyan
if (Test-Port 8080) {
    Write-Host '      已在运行 (8080)' -ForegroundColor DarkGray
} else {
    Push-Location $ServerDir
    go build -o bin/server.exe ./cmd/server
    Pop-Location
    New-Item -ItemType Directory -Force -Path (Join-Path $ServerDir 'bin') | Out-Null
    Start-Process -FilePath (Join-Path $ServerDir 'bin\server.exe') `
        -WorkingDirectory $ServerDir `
        -RedirectStandardOutput (Join-Path $ServerDir 'bin\out.log') `
        -RedirectStandardError (Join-Path $ServerDir 'bin\err.log') `
        -WindowStyle Hidden
    for ($i = 0; $i -lt 20 -and -not (Test-Port 8080); $i++) { Start-Sleep -Milliseconds 500 }
    Write-Host '      已启动 http://127.0.0.1:8080' -ForegroundColor Green
}

Write-Host '[4/4] 桌面客户端 ...' -ForegroundColor Cyan
if (Test-Path $ClientExe) {
    if (Get-Process IMOffice -ErrorAction SilentlyContinue) {
        Write-Host '      已在运行' -ForegroundColor DarkGray
    } else {
        Start-Process -FilePath $ClientExe
        Write-Host '      已启动' -ForegroundColor Green
    }
} else {
    Write-Host '      未找到 exe，请先执行 scripts\build-client.ps1' -ForegroundColor Yellow
}

Write-Host ''
Write-Host '完成。健康检查：' -ForegroundColor Cyan
try {
    (Invoke-WebRequest -Uri 'http://127.0.0.1:8080/health' -UseBasicParsing -TimeoutSec 5).Content
} catch {
    Write-Host '  健康检查失败：' $_.Exception.Message -ForegroundColor Red
}
