# 停止本地开发环境进程（不卸载、不删数据）
# 用法：powershell -ExecutionPolicy Bypass -File .\scripts\stop-dev.ps1
$ErrorActionPreference = 'Continue'

Write-Host '停止桌面客户端 ...' -ForegroundColor Cyan
Get-Process IMOffice, IMOffice-debug -ErrorAction SilentlyContinue | Stop-Process -Force

Write-Host '停止后端服务 ...' -ForegroundColor Cyan
Get-Process server -ErrorAction SilentlyContinue |
    Where-Object { $_.Path -like '*\IM\server\bin\*' } |
    Stop-Process -Force

Write-Host '停止 MySQL ...' -ForegroundColor Cyan
& 'D:\Dev\SDK\mysql\bin\mysqladmin.exe' -u root -p123456 shutdown 2>$null

Write-Host '停止 Redis ...' -ForegroundColor Cyan
& 'D:\Dev\SDK\redis\redis-cli.exe' -p 6379 shutdown 2>$null

Write-Host '已停止。' -ForegroundColor Green
