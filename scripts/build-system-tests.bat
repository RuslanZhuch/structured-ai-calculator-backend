@echo off
if "%1"=="" (
    echo Usage: %0 ^<module_name^>
    echo Example: %0 calculator
    exit /b 1
)

set MODULE_NAME=%1
set TEST_FILE=%MODULE_NAME%_test.go

echo Building tests for module: %MODULE_NAME%
echo Test file: %TEST_FILE%

cd /d "%~dp0\..\src"

if not exist "%TEST_FILE%" (
    echo Error: Test file %TEST_FILE% not found in src directory
    exit /b 1
)

echo Running go test -c to build test binary...
go test -c -o "%MODULE_NAME%_test.exe"

if %ERRORLEVEL% equ 0 (
    echo Successfully built test binary: %MODULE_NAME%_test.exe
) else (
    echo Error: Failed to build test binary
    exit /b 1
)
