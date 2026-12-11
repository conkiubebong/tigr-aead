# Builds each test natively (--release; the interpreter is far slower) and runs it.
# Needs daomai and the dependency checkouts beside this repository.
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 [-Daomai path\to\daomai.exe]
param([string]$Daomai = 'daomai')
$root = Split-Path $PSScriptRoot -Parent
Set-Location $root
$parent = Split-Path $root -Parent
$failed = 0
foreach ($t in 'test_aead') {
    $exe = Join-Path ([IO.Path]::GetTempPath()) "$t-$PID.exe"
    & $Daomai build "tests/$t.tg" --path . --path tests --path (Join-Path $parent 'tigr-sha256') --release -o $exe
    if ($LASTEXITCODE -ne 0) { $failed++; continue }
    & $exe
    if ($LASTEXITCODE -ne 0) { $failed++ }
    Remove-Item $exe -ErrorAction SilentlyContinue
}
if ($failed -gt 0) { Write-Host "FAILED: $failed test file(s)"; exit 1 }
Write-Host 'ALL TEST FILES PASSED'
