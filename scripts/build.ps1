# Windows x64, Go + Node at build time only.
param([string]$Destination = 'outputs/MacroDeck.exe')
. "$PSScriptRoot\tools.ps1"
Push-Location $Root
$prior = $env:CGO_ENABLED
try {
    $env:CGO_ENABLED = '0'
    Initialize-DeckWeb
    New-Item -ItemType Directory -Force -Path 'outputs' | Out-Null
    Invoke-DeckCommand (Find-DeckGo) @('build','-trimpath','-ldflags','-s -w -H=windowsgui','-o',$Destination,'./cmd/macrodeck')
    Copy-Item -LiteralPath 'THIRD-PARTY-NOTICES.txt' -Destination 'outputs/THIRD-PARTY-NOTICES.txt'
    Get-Item -LiteralPath $Destination | Select-Object FullName,Length
} finally {
    $env:CGO_ENABLED = $prior
    Pop-Location
}
