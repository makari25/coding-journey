:: Display whole file
type file.txt

:: Display page by page
more file.txt

:: Read line by line
for /f "tokens=*" %%i in (file.txt) do echo %%i