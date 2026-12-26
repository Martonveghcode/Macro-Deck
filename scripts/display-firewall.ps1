param([switch]$Remove)
$ErrorActionPreference = 'Stop'
$admin = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
if (-not $admin.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    $argsList = @('-NoProfile', '-File', ('"' + $PSCommandPath + '"'))
    if ($Remove) { $argsList += '-Remove' }
    $proc = Start-Process -FilePath "$env:SystemRoot\System32\WindowsPowerShell\v1.0\powershell.exe" -Verb RunAs -WindowStyle Hidden -ArgumentList $argsList -Wait -PassThru
    if ($proc.ExitCode -ne 0) { throw 'Windows could not update the Macro Deck rule.' }
    return
}
$name = 'MacroDeck-PairedDisplay-8768'
if ($Remove) {
    Remove-NetFirewallRule -Name $name
} else {
    $binary = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..\outputs\MacroDeck.exe')).Path
    if (-not (Get-NetFirewallRule -Name $name -ErrorAction SilentlyContinue)) {
        New-NetFirewallRule -Name $name -DisplayName 'Macro Deck paired display (TCP 8768)' -Direction Inbound -Action Allow -Profile Private -Protocol TCP -LocalPort 8768 -Program $binary -RemoteAddress LocalSubnet -EdgeTraversalPolicy Block | Out-Null
    }
    $previous = Get-NetFirewallRule -Name 'MacroDeck-PairedDisplay-8766' -ErrorAction SilentlyContinue
    if ($previous -and ($previous | Get-NetFirewallApplicationFilter).Program -eq $binary) {
        $previous | Remove-NetFirewallRule
    }
}
