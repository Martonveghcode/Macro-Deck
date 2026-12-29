# Windows x64, Go + Node at build time only.
param([string]$Destination = 'outputs/MacroDeck.exe')
. "$PSScriptRoot\tools.ps1"
Push-Location $Root
$prior = $env:CGO_ENABLED
try {
    $env:CGO_ENABLED = '0'
    Initialize-DeckWeb
    $folder = Split-Path -Parent ($ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Destination))
    $effects = Join-Path $folder 'backgrounds'
    New-Item -ItemType Directory -Force -Path $effects | Out-Null
    $manifest = Get-Content -Raw -LiteralPath 'web/dist/backgrounds.json' | ConvertFrom-Json
    foreach ($item in $manifest.PSObject.Properties) {
        $source = Join-Path 'web/dist' $item.Name
        $target = Join-Path $effects (Split-Path -Leaf $source)
        Copy-Item -LiteralPath $source -Destination $target
        if ((Get-FileHash -LiteralPath $target).Hash -ne $item.Value) { throw "Invalid background file $target" }
    }
    Invoke-DeckCommand (Find-DeckGo) @('build','-trimpath','-ldflags','-s -w -H=windowsgui','-o',$Destination,'./cmd/macrodeck')
    Copy-Item -LiteralPath 'THIRD-PARTY-NOTICES.txt' -Destination $folder
    Get-Item -LiteralPath $Destination | Select-Object FullName,Length
} finally {
    $env:CGO_ENABLED = $prior
    Pop-Location
}
