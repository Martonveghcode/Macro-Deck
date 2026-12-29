param([string]$Backup = '',[switch]$Race)
. "$PSScriptRoot\tools.ps1"
Push-Location $Root
$oldBackup = $env:KEYWEFT_BACKUP
$oldPath = $env:PATH
$oldCC = $env:CC
$oldCGO = $env:CGO_ENABLED
try {
    if ($Backup) { $env:KEYWEFT_BACKUP = (Resolve-Path -LiteralPath $Backup).Path }
    if (-not $env:MACRODECK_TEST_EXE -and (-not (Test-Path -LiteralPath 'outputs\MacroDeck.exe') -or -not (Test-Path -LiteralPath 'web\dist\backgrounds.json'))) {
        & "$PSScriptRoot\build.ps1"
    }
    Build-DeckProbe
    $go = Find-DeckGo
    Invoke-DeckCommand $go @('vet','./...')
    $options = @('test','-v','-count=1','-timeout','60s')
    if ($Race) {
        $compiler = Join-Path $Root 'work\llvm-mingw-20261215-ucrt-x86_64\bin'
        if (Test-Path -LiteralPath (Join-Path $compiler 'clang.exe')) {
            $env:PATH = "$compiler;$env:PATH"
            $env:CC = 'clang'
        }
        $env:CGO_ENABLED = '1'
        $options += '-race'
    }
    Invoke-DeckCommand $go ($options + './...')
    Invoke-DeckCommand 'node.exe' @('tests/release.mjs')
    Invoke-DeckCommand 'node.exe' @('tests/layout.mjs')
    Invoke-DeckCommand 'node.exe' @('tests/prompts.mjs')
    Invoke-DeckCommand 'node.exe' @('tests/backgrounds.mjs')
} finally {
    $env:KEYWEFT_BACKUP = $oldBackup
    $env:PATH = $oldPath
    $env:CC = $oldCC
    $env:CGO_ENABLED = $oldCGO
    Pop-Location
}
