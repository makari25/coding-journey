@echo off
call :myfunction arg1 arg2
exit /b

:myfunction
echo First parameter: %1
echo Second parameter: %2
exit /b