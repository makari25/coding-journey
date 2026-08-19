::Loop over a list
for %%i in (1 2 3 4 5) do echo %%i
::Numeric range loop
for /l %%i in (1,1,10) do echo %%i
::Loop over files
for %%f in (*.txt) do echo %%f
::Loop over directories
for /d %%d in (*) do echo Directory: %%d
:: Recursive file loop
for /r C:\temp %%f in (*.txt) do echo %%f
::Parse file contents
for /f "tokens=1-3 delims=," %%a in (data.csv) do (
    echo Column1: %%a Column2: %%b Column3: %%c
)
