$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent $PSScriptRoot

function Find-DeckGo {
    $portable = Join-Path $Root 'work\go\bin\go.exe'
    if (Test-Path -LiteralPath $portable) { return $portable }
    return (Get-Command go.exe -ErrorAction Stop).Source
}

function Invoke-DeckCommand {
    param([string]$Program, [string[]]$Arguments)
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program exited with code $LASTEXITCODE" }
}

function Initialize-DeckWeb {
    Push-Location (Join-Path $Root 'web')
    try {
        Invoke-DeckCommand 'npm.cmd' @('ci','--no-fund','--no-audit')
        Invoke-DeckCommand 'npm.cmd' @('run','build')
    } finally { Pop-Location }
}

function Build-DeckProbe {
    Invoke-DeckCommand (Find-DeckGo) @('build','-trimpath','-ldflags','-s -w -H=windowsgui','-o','tests/sandbox/probe.exe','./tests/sandbox/probe')
}
