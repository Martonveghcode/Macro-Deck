@echo off
start "" "%~dp0outputs\MacroDeck.exe" -inbox
if errorlevel 1 pause
