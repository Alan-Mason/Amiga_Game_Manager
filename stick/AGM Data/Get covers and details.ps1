# Adds a cover, the release date and a short description to every game on this stick.
# The work is done by "Get covers and details.cs" beside this file; Windows' own PowerShell builds and runs it.
# It only adds files to the Covers folder. Games and existing covers are not changed.
$ErrorActionPreference = 'Stop'
$stick = Split-Path -Parent $PSScriptRoot
$keep  = Join-Path $env:LOCALAPPDATA 'WHDLoad Carousel'   # the name it had first, so an earlier download is used again
try {
    Add-Type -Path (Join-Path $PSScriptRoot 'Get covers and details.cs') -IgnoreWarnings -ReferencedAssemblies System.Core, System.Drawing, System.IO.Compression, System.IO.Compression.FileSystem, System.Xml
    $result = [GameDetails]::Run($stick, $keep)
} catch {
    Write-Host ''
    Write-Host "It stopped: $($_.Exception.GetBaseException().Message)"
    $result = 1
}
exit $result
