@echo off
rem Entry point for Windows. tool\bootstrap.ps1 checks the name of the command, gets the pinned Go on first use and builds tool\.
rem The system's go and kompou are never used, and nothing outside this folder is changed.
setlocal
if /i "%~1"=="clean" goto clean
"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "%~dp0tool\bootstrap.ps1" "%~1"
if errorlevel 1 exit /b 1
"%~dp0.toolchain\bin\arcade.exe" %*
exit /b %errorlevel%

:clean
if not "%~2"=="" (
  echo arcade: clean takes no arguments, so nothing was removed. 1>&2
  exit /b 1
)
if exist "%~dp0.toolchain" rd /s /q "%~dp0.toolchain"
if exist "%~dp0.toolchain" (
  echo arcade: cannot remove all of .toolchain. Close the launcher and the games, and try again. 1>&2
  exit /b 1
)
echo Removed .toolchain
exit /b 0
