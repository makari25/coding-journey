@echo off
setlocal enabledelayedexpansion

:: ========== MAIN MENU ==========
:menu
cls
echo ================================
echo        BATCH MASTER SCRIPT
echo ================================
echo 1. Hello World
echo 2. Variables & Arithmetic
echo 3. Loop through files
echo 4. File operations
echo 5. Function with return
echo 6. Exit
echo ================================
set /p choice=Enter your choice: 

if "%choice%"=="1" goto option1
if "%choice%"=="2" goto option2
if "%choice%"=="3" goto option3
if "%choice%"=="4" goto option4
if "%choice%"=="5" goto option5
if "%choice%"=="6" exit /b
echo Invalid choice & pause & goto menu

:option1
echo Hello, World!
pause
goto menu

:option2
set /a num1=10
set /a num2=20
set /a sum=num1+num2
echo %num1% + %num2% = %sum%
pause
goto menu

:option3
echo Text files in current directory:
for %%f in (*.txt) do echo - %%f
pause
goto menu

:option4
:: Create a temp folder and copy a file
mkdir temp
echo Sample text > temp\sample.txt
echo Created temp\sample.txt
copy temp\sample.txt temp\copy.txt > nul
echo Copied to temp\copy.txt
pause
goto menu

:option5
call :multiply 6 7 product
echo 6 * 7 = %product%
pause
goto menu

:: ========== FUNCTION ==========
:multiply
set /a result=%1 * %2
endlocal & set "%~3=%result%"
exit /b