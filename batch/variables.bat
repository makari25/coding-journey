@echo off
set name=John
echo Hello %name%

:: User input
set /p user=Enter your name: 
echo Welcome %user%

:: Arithmetic
set /a result=5+3
echo 5 + 3 = %result%
set /a count=0
set /a count+=1
echo Count: %count%