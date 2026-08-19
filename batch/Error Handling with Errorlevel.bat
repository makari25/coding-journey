@echo off
somecommand
if errorlevel 1 (
    echo Command failed with errorlevel %errorlevel%
) else (
    echo Command succeeded
)