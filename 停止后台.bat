@echo off
rem 停掉本工具的后台服务（只停 8766 端口的本程序）
powershell -NoProfile -Command "try { Invoke-WebRequest -Uri 'http://127.0.0.1:8766/api/exit' -Method POST -UseBasicParsing | Out-Null; Write-Host '已发送退出' } catch { Write-Host '后台好像没在运行' }"
pause
