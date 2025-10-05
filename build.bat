@echo off
echo Building Secrets Manager (Console Version)...
echo.

REM Generate resource file (if icon exists)
if exist icon.ico (
    echo Embedding icon...
    go run github.com/akavel/rsrc -manifest app.manifest -ico icon.ico -o rsrc.syso
) else (
    echo No icon.ico found, building without icon...
    if exist app.manifest (
        go run github.com/akavel/rsrc -manifest app.manifest -o rsrc.syso
    )
)

REM Build the application
echo Compiling application...
go build -ldflags="-s -w" -o secrets-manager.exe

REM Clean up
if exist rsrc.syso del rsrc.syso

echo.
echo Build complete! Run secrets-manager.exe
pause
