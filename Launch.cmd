@echo off
"%~dp0outputs\MacroDeck.exe" -config "%~dp0config\deck.json"
if errorlevel 1 pause
