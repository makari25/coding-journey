@echo off
setlocal enabledelayedexpansion
set arr[0]=Apple
set arr[1]=Banana
set arr[2]=Cherry

for /l %%i in (0,1,2) do (
    echo Element %%i: !arr[%%i]!
)