@echo off
set str=Hello World

:: Substring (first 5 characters)
echo %str:~0,5%

:: Substring from end (last 5 characters)
echo %str:~-5%

:: Replace text
echo %str:World=There%

:: Concatenate
set a=Hello
set b=World
set c=%a% %b%
echo %c%