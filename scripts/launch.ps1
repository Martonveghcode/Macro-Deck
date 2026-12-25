param([string]$Config = (Join-Path $PSScriptRoot '..\config\deck.json'),[switch]$NoOpen)
$ErrorActionPreference = 'Stop'
$binary = Join-Path $PSScriptRoot '..\outputs\MacroDeck.exe'
if ($NoOpen) { & $binary -config $Config -open=false }
else { & $binary -config $Config }
