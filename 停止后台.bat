@echo off
rem Stop HomeIPHunter background service (port 8766 only)
powershell -NoProfile -Command "try { Invoke-WebRequest -Uri 'http://127.0.0.1:8766/api/exit' -Method POST -UseBasicParsing | Out-Null; Write-Host 'Exit sent' } catch { Write-Host 'Backend not running' }"
pause
