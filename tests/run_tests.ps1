# Runs every test of tigr-mime from the repository root.
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 [-Daomai path\to\daomai.exe]
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }))
Set-Location (Join-Path $PSScriptRoot '..')
& $Daomai run --strict --path . tests/mime_probe.tg
if ($LASTEXITCODE -ne 0) { Write-Host 'FAILED mime_probe'; exit 1 }
Write-Host 'all tigr-mime tests passed'
