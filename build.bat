@echo off
rem Windows one-click build: requires Go 1.23+
rem ASCII only to avoid garbled text on Chinese Windows cmd (GBK codepage).
rem Note: this script outputs HomeIPHunter.exe; release builds use the Chinese exe name.
setlocal
cd /d %~dp0
rem Deliverable zip name carries the version to avoid duplicate downloads.
rem Keep VERSION in sync with the version field in server.go (without -prototype).
set VERSION=0.1.10
if not exist dist mkdir dist
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H windowsgui" -o "dist\HomeIPHunter.exe" .
if %errorlevel% neq 0 (echo Build failed, please check Go is installed.& pause& exit /b 1)
copy /y "*.txt" dist\ >nul
for %%f in (*.bat) do if /i not "%%f"=="build.bat" copy /y "%%f" dist\ >nul
echo Build done: dist\HomeIPHunter.exe
powershell -NoProfile -Command "Compress-Archive -Path dist\* -DestinationPath ('HomeIPHunter-Windows-v' + $env:VERSION + '.zip') -Force"
echo Zip done: HomeIPHunter-Windows-v%VERSION%.zip
pause
