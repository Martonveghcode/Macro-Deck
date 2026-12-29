param([int]$AloneSeconds=600,[int]$ConnectedSeconds=1200,[int]$Interval=5,[switch]$Smoke)
. "$PSScriptRoot\tools.ps1"
Push-Location $Root
try {
    if (-not (Test-Path -LiteralPath 'web\dist\backgrounds.json')) { Initialize-DeckWeb }
    Invoke-DeckCommand (Find-DeckGo) @('build','-tags','decktools','-trimpath','-ldflags','-s -w -H=windowsgui','-o','work/MacroDeckBench.exe','./cmd/macrodeck')
    Build-DeckProbe
    New-Item -ItemType Directory -Force -Path 'work' | Out-Null
    if ($Smoke) {
        Invoke-DeckCommand 'python.exe' @('benchmarks/idle.py','--smoke')
        Invoke-DeckCommand 'python.exe' @('benchmarks/actions.py','--smoke')
    } else {
        Invoke-DeckCommand 'python.exe' @('benchmarks/idle.py','--alone',"$AloneSeconds",'--connected',"$ConnectedSeconds",'--interval',"$Interval")
        Invoke-DeckCommand 'python.exe' @('benchmarks/actions.py')
        Invoke-DeckCommand 'python.exe' @('benchmarks/reconnect.py')
        Invoke-DeckCommand 'python.exe' @('benchmarks/recovery.py')
        Invoke-DeckCommand 'python.exe' @('benchmarks/report.py')
    }
} finally { Pop-Location }
