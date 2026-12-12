@echo off
setlocal
cd /d "%~dp0"
if exist screenoff.exe (
  screenoff.exe install %*
) else (
  echo Extract a Windows release with both executables, or run scripts\install.ps1 from source.
  exit /b 1
)
