@echo off
rem Windows 一键构建：需要 Go 1.23+
setlocal
cd /d %~dp0
if not exist dist mkdir dist
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H windowsgui" -o "dist\家宽猎手.exe" .
if %errorlevel% neq 0 (echo 构建失败，请确认 Go 已安装。& pause& exit /b 1)
copy /y "停止后台.bat" dist\ >nul
copy /y "使用说明.txt" dist\ >nul
echo 构建完成：dist\家宽猎手.exe
pause
