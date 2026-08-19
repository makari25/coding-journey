@echo off
choice /c YN /m "Do you want to continue?"
if errorlevel 2 goto no
if errorlevel 1 goto yes

:yes
echo You chose Yes
exit /b

:no
echo You chose No
exit /b