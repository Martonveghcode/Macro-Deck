# Serve the watched asset directory through the same authenticated Go origin.
. "$PSScriptRoot\tools.ps1"
Push-Location $Root
$watcher = $null
try {
    Initialize-DeckWeb
    New-Item -ItemType Directory -Force -Path 'work' | Out-Null
    Invoke-DeckCommand (Find-DeckGo) @('build','-tags','decktools','-o','work/MacroDeckDev.exe','./cmd/macrodeck')
    $watcher = Start-Process -FilePath 'node.exe' -WorkingDirectory (Join-Path $Root 'web') -ArgumentList @('node_modules/vite/bin/vite.js','build','--watch') -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $Root 'work/vite.log') -RedirectStandardError (Join-Path $Root 'work/vite-errors.log')
    Write-Host 'Refresh the page after Vite builds. Restart this script after Go or JSON edits.'
    if (-not (Test-Path -LiteralPath 'work/dev.local.json')) {
        Copy-Item -LiteralPath 'config/deck.json' -Destination 'work/dev.local.json'
    }
    & .\work\MacroDeckDev.exe -dev -config work/dev.local.json
} finally {
    if ($watcher -and -not $watcher.HasExited) { Stop-Process -InputObject $watcher }
    Pop-Location
}
