# Builds each test natively (--release; the interpreter is far slower) and runs it.
# Needs daomai and tigr_sha256 checked out beside this repository (or set -Sha256Dir).
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 [-Daomai path\to\daomai.exe]
param([string]$Daomai = 'daomai', [string]$Sha256Dir = '')
$root = Split-Path $PSScriptRoot -Parent
Set-Location $root
if (-not $Sha256Dir) { $Sha256Dir = Join-Path (Split-Path $root -Parent) 'tigr_sha256' }
$failed = 0
foreach ($t in 'test_hmac') {
    $exe = Join-Path ([IO.Path]::GetTempPath()) "$t-$PID.exe"
    & $Daomai build "tests/$t.tg" --path . --path tests --path $Sha256Dir --release -o $exe
    if ($LASTEXITCODE -ne 0) { $failed++; continue }
    & $exe
    if ($LASTEXITCODE -ne 0) { $failed++ }
    Remove-Item $exe -ErrorAction SilentlyContinue
}
if ($failed -gt 0) { Write-Host "FAILED: $failed test file(s)"; exit 1 }
Write-Host 'ALL TEST FILES PASSED'
