@echo off
setlocal EnableExtensions EnableDelayedExpansion

set "ROOT=%~dp0"
set "FRONTEND=%ROOT%frontend"
set "RELEASE_DIR=%ROOT%release"
set "APP_PKG=%ROOT%cmd\server"
set "APP_NAME=suifan"
set "VERSION=%~1"

if "%VERSION%"=="" set "VERSION=0.0.1"
if not exist "%RELEASE_DIR%" mkdir "%RELEASE_DIR%"

if not exist "%FRONTEND%\node_modules" (
    pushd "%FRONTEND%"
    call npm ci
    if errorlevel 1 (
        echo Frontend dependency install failed.
        popd
        exit /b 1
    )
    popd
)

pushd "%FRONTEND%"
call npm run build
if errorlevel 1 (
    echo Frontend build failed.
    popd
    exit /b 1
)
popd

set "CGO_ENABLED=0"

call :build_target windows amd64
if errorlevel 1 exit /b 1
call :build_target windows arm64
if errorlevel 1 exit /b 1
call :build_target linux amd64
if errorlevel 1 exit /b 1
call :build_target linux arm64
if errorlevel 1 exit /b 1
call :build_target linux arm 7
if errorlevel 1 exit /b 1

echo Build success. Output directory: %RELEASE_DIR%
exit /b 0

:build_target
set "TARGET_OS=%~1"
set "TARGET_ARCH=%~2"
set "TARGET_ARM=%~3"
set "GOOS=%TARGET_OS%"
set "GOARCH=%TARGET_ARCH%"
set "GOARM="
set "TARGET_NAME=%TARGET_ARCH%"

if /i "%TARGET_ARCH%"=="arm" (
    if "%TARGET_ARM%"=="" set "TARGET_ARM=7"
    set "GOARM=%TARGET_ARM%"
    set "TARGET_NAME=armv%TARGET_ARM%"
)

set "OUT=%RELEASE_DIR%\%APP_NAME%-%TARGET_OS%-%TARGET_NAME%"
if /i "%TARGET_OS%"=="windows" set "OUT=%OUT%.exe"

set "APP_VERSION=%VERSION%+%TARGET_OS%-%TARGET_NAME%"
set "LDFLAGS=-X anime-rss-downloader/app/api.AppVersion=%APP_VERSION%"
if /i "%TARGET_OS%"=="windows" set "LDFLAGS=-H=windowsgui -X anime-rss-downloader/app/api.AppVersion=%APP_VERSION%"
echo Building %APP_NAME% for %TARGET_OS%/%TARGET_NAME% with version %APP_VERSION% ...

go build -ldflags "%LDFLAGS%" -o "%OUT%" "%APP_PKG%"
if errorlevel 1 (
    echo Build failed for %TARGET_OS%/%TARGET_NAME%.
    exit /b 1
)

echo Build success: %OUT%
exit /b 0
