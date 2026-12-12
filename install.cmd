@echo off
setlocal
cd /d "%~dp0"
if exist dozedesk.exe (
  dozedesk.exe install %*
) else (
  echo Extract a Windows release with both executables, or run scripts\install.ps1 from source.
  exit /b 1
)
