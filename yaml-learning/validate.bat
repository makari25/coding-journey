@echo off
REM ============================================
REM YAML Validation Script for Windows
REM ============================================

echo.
echo === YAML Validator ===
echo.

if "%~1"=="" (
    echo Usage: validate.bat filename.yaml
    echo Example: validate.bat 01_basic.yaml
    echo.
    echo Validating ALL YAML files...
    echo.
    
    REM Validate all YAML files
    for %%f in (*.yaml *.yml) do (
        echo Validating: %%f
        yamllint %%f 2>nul
        if errorlevel 1 (
            echo   [FAILED] %%f
        ) else (
            echo   [OK] %%f
        )
    )
) else (
    echo Validating: %~1
    yamllint %~1
    if errorlevel 1 (
        echo.
        echo [FAILED] %~1 has errors
    ) else (
        echo.
        echo [OK] %~1 is valid
    )
)

echo.
pause