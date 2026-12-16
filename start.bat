@echo off
rem Switch console to UTF-8 so non-ASCII output does not get garbled in GBK terminals.
chcp 65001 >nul 2>&1
rem ARTEX Watchdog Startup Script (Windows)
rem
rem Usage:
rem   start.bat                  Run in foreground (Ctrl-C to stop)
rem   start.bat -addr :9000      Additional flags are passed through to artex as-is
rem
rem It does one thing only: launch artex.exe, and decide whether to restart it based on its exit code.
rem
rem   0      Normal user stop          -> exit loop
rem   75     Restart requested by app  -> restart immediately ("One-Click Update" or "Rollback" clicked in UI)
rem   Other  Crash                     -> restart after backoff (1->2->4... up to 60s)
rem
rem Download, SHA256 verification, and binary replacement are NOT handled here; artex does all of
rem that on startup (selfupdate package). Keep the script simple; see notes at the top of start.sh.

setlocal enabledelayedexpansion
cd /d "%~dp0"

set "BIN=artex.exe"
if not exist "%BIN%" (
	echo [artex] Executable not found: %BIN% 1>&2
	exit /b 1
)

set "RESTART_CODE=75"
set "MAX_DELAY=60"
set /a delay=1

:loop
"%BIN%" %*
set "code=!ERRORLEVEL!"

if "!code!"=="0" (
	echo [artex] Exited normally
	exit /b 0
)

if "!code!"=="%RESTART_CODE%" (
	rem Update/rollback ready: artex will apply the new binary on startup.
	echo [artex] Restart requested (applying new version)...
	set /a delay=1
	goto loop
)

echo [artex] Exited abnormally ^(code=!code!^), restarting in !delay!s 1>&2
rem timeout fails in redirected consoles; fall back to ping (waiting N seconds needs N+1 pings).
set /a pings=!delay!+1
ping -n !pings! 127.0.0.1 >nul 2>&1
set /a delay=!delay!*2
if !delay! gtr %MAX_DELAY% set /a delay=%MAX_DELAY%
goto loop
