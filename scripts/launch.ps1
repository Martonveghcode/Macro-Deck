param([string]$Config = '',[switch]$NoOpen,[switch]$Open)
$ErrorActionPreference = 'Stop'
$binary = Join-Path $PSScriptRoot '..\outputs\MacroDeck.exe'
$options = @()
if ($Open -and -not $NoOpen) { $options += '-open=true' }
if ($Config) { $options += @('-config',$Config) }
& $binary @options
