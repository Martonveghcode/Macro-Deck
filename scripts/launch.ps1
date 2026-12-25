param([string]$Config = '',[switch]$NoOpen)
$ErrorActionPreference = 'Stop'
$binary = Join-Path $PSScriptRoot '..\outputs\MacroDeck.exe'
$options = @()
if ($NoOpen) { $options += '-open=false' }
if ($Config) { $options += @('-config',$Config) }
& $binary @options
