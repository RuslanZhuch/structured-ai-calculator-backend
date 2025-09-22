@echo off
if "%1"=="" (
    echo Usage: %0 ^<module_name^>
    echo Example: %0 calculator
    exit /b 1
)

set MODULE_NAME=%1
set TEST_FILE=%MODULE_NAME%_test.go

echo Running tests for module: %MODULE_NAME%
echo Test file: %TEST_FILE%
echo.

cd /d "%~dp0\..\src"

if not exist "%TEST_FILE%" (
    echo Error: Test file %TEST_FILE% not found in src directory
    exit /b 1
)

echo Starting test execution...
echo ================================================

go test -v -timeout 30s

echo ================================================

if %ERRORLEVEL% equ 0 (
    echo.
    echo ✓ All tests completed successfully!
) else (
    echo.
    echo ✗ Tests failed with exit code %ERRORLEVEL%
    exit /b %ERRORLEVEL%
)
