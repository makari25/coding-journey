@echo off
call :add 5 3 result
echo Result: %result%
exit /b

:add
set /a local_result=%1 + %2
endlocal & set "%~3=%local_result%"
exit /b