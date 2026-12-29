# Create the Windows distribution in a new directory. Never zip the user's outputs folder.
param([switch]$Race,[switch]$SkipTests)
. "$PSScriptRoot\tools.ps1"
Push-Location $Root
$previous = $env:MACRODECK_TEST_EXE
try {
    $version = (Get-Content -LiteralPath 'web/package.json' -Raw | ConvertFrom-Json).version
    $name = "MacroDeck-v$version-windows-x64"
    $stage = Join-Path $Root ("work\release-" + [guid]::NewGuid().ToString('N'))
    $exe = Join-Path $stage 'MacroDeck.exe'
    $pack = 'work/mdi-pack/package'
    if (-not (Test-Path -LiteralPath "$pack/package.json") -or
        (Get-Content -LiteralPath "$pack/package.json" -Raw | ConvertFrom-Json).version -ne '7.4.47') {
        throw 'Prepare @mdi/svg 7.4.47 in work/mdi-pack as described in README.md.'
    }
    & "$PSScriptRoot\build.ps1" -Destination $exe
    Invoke-DeckCommand 'node.exe' @('scripts/mdi-pack.mjs',$pack,(Join-Path $stage 'icons'))
    if (-not $SkipTests) {
        $env:MACRODECK_TEST_EXE = $exe
        & "$PSScriptRoot\test.ps1" -Race:$Race
    }

    $allowed = @('MacroDeck.exe','THIRD-PARTY-NOTICES.txt','icons/mdi.json','icons/LICENSE')
    $manifest = Get-Content -LiteralPath 'web/dist/backgrounds.json' -Raw | ConvertFrom-Json
    foreach ($item in $manifest.PSObject.Properties) {
        $allowed += 'backgrounds/' + (Split-Path -Leaf $item.Name)
    }
    $actual = Get-ChildItem -LiteralPath $stage -Recurse -File -Force | ForEach-Object {
        $_.FullName.Substring($stage.Length + 1).Replace('\','/')
    }
    if (Compare-Object $allowed $actual -CaseSensitive) { throw 'Unexpected release contents' }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $archive = Join-Path $Root "outputs\$name.zip"
    New-Item -ItemType Directory -Force -Path 'outputs' | Out-Null
    $temp = "$stage.zip"
    [IO.Compression.ZipFile]::CreateFromDirectory($stage,$temp)
    Copy-Item -LiteralPath $temp -Destination $archive
    $hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
    Set-Content -LiteralPath "$archive.sha256" -Encoding ASCII -Value "$hash  $name.zip"
    Write-Host "Verified release directory $stage"
    Write-Host "Archive SHA256 $hash"
} finally {
    $env:MACRODECK_TEST_EXE = $previous
    Pop-Location
}
