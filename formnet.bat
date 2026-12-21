@echo off
setlocal
if /i "%~1"=="build" goto build
if exist "%~dp0bin\formnet.exe" goto start
echo [formnet] building bin\formnet.exe 1>&2
pushd "%~dp0"
set CGO_ENABLED=0
go build -trimpath -o bin\formnet.exe ./cmd/formnet 1>&2
popd
:start
"%~dp0bin\formnet.exe" %*
exit /b %errorlevel%
:build
call "%~dp0build_app.bat" %2 %3 %4 %5 %6
exit /b %errorlevel%
