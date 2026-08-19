@echo off
set var=hello
if "%var%"=="hello" (
    echo It's hello
) else (
    echo Not hello
)

:: Case-insensitive comparison
if /i "%var%"=="HELLO" echo Case insensitive

:: File existence
if exist "C:\temp\file.txt" echo File exists

:: Variable defined?
if defined var echo var is defined