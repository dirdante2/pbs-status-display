@echo off
setlocal
cd /d "%~dp0"
set "PYTHONPATH=%~dp0..\..\.cache\geraetetest"
set "PY=%USERPROFILE%\.cache\codex-runtimes\codex-primary-runtime\dependencies\python\python.exe"
if exist "%PY%" goto ready
set "PY=python"
py -3 -V >nul 2>nul
if not errorlevel 1 set "PY=py"
:ready
"%PY%" -m mpremote --help >nul 2>nul
if errorlevel 1 (
  echo Python 3 und mpremote erforderlich. Anleitung siehe README.md
  goto end
)
"%PY%" start.py
if errorlevel 1 echo Test fehlgeschlagen. USB-Verbindung pruefen und RESET druecken.
:end
pause
