# Run after a successful Windows production build. Only ship the named files.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$bin = Join-Path $root 'build/bin'
$exe = Join-Path $bin 'Pawnix.exe'
$guide = Join-Path $root 'WINDOWS.md'
$version = (Get-Content -Raw -LiteralPath (Join-Path $root 'wails.json') | ConvertFrom-Json).info.productVersion
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid package version' }
$name = "Pawnix-$version-windows-amd64.zip"
$archive = Join-Path $bin $name
$hash = (Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash
Compress-Archive -LiteralPath $exe,$guide -DestinationPath $archive -Force
$check = Join-Path $bin ("verify-" + [guid]::NewGuid().ToString('N'))
Expand-Archive -LiteralPath $archive -DestinationPath $check
if ((Get-FileHash -LiteralPath (Join-Path $check 'Pawnix.exe')).Hash -ne $hash -or
    (Get-FileHash -LiteralPath (Join-Path $check 'WINDOWS.md')).Hash -ne (Get-FileHash -LiteralPath $guide).Hash -or
    @(Get-ChildItem -LiteralPath $check -Force).Count -ne 2) {
    throw 'Archive integrity check failed'
}
Remove-Item -LiteralPath (Join-Path $check 'Pawnix.exe'),(Join-Path $check 'WINDOWS.md')
Remove-Item -LiteralPath $check
$checksum = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash
Set-Content -LiteralPath "$archive.sha256" -Value "$checksum  $name" -Encoding ascii
Write-Output "Verified $archive ($checksum)"
