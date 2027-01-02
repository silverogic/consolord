#requires -Version 5.1
# Build the Blood phase-0 spike and assemble the self-contained proof site.
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File .\build.ps1
# Optional: -SkipProof to build only dist/.
param(
    [switch]$SkipProof
)
$ErrorActionPreference = "Stop"
$proj = $PSScriptRoot
$repo = Split-Path $proj -Parent

$bloodBin = Join-Path $env:LOCALAPPDATA "Programs\Blood\bin"
$llvmBin = Join-Path $env:LOCALAPPDATA "Programs\LLVM-23.1.7\LLVM\bin"
if (Test-Path $bloodBin) { $env:Path = "$bloodBin;$llvmBin;" + $env:Path }

Push-Location $proj
try {
    Write-Host "== blood 0.0.30 checks =="
    blood check
    if ($LASTEXITCODE -ne 0) { throw "blood check failed" }
    blood test
    if ($LASTEXITCODE -ne 0) { throw "blood test failed" }
    blood lint
    if ($LASTEXITCODE -ne 0) { throw "blood lint failed" }

    New-Item -ItemType Directory -Force -Path "dist" | Out-Null

    Write-Host "== wasm32-unknown-unknown cdylib =="
    $sw = [Diagnostics.Stopwatch]::StartNew()
    blood build blood_phase0.root --target wasm32-unknown-unknown --emit cdylib -o "dist\blood_phase0.wasm"
    if ($LASTEXITCODE -ne 0) { throw "wasm build failed" }
    $sw.Stop()
    Write-Host ("wasm build: {0:N2}s, {1:N0} bytes" -f $sw.Elapsed.TotalSeconds, (Get-Item "dist\blood_phase0.wasm").Length)

    Write-Host "== native windows-x64 harness =="
    $sw = [Diagnostics.Stopwatch]::StartNew()
    blood build blood_phase0.main -o "dist\blood_phase0.exe"
    if ($LASTEXITCODE -ne 0) { throw "native build failed" }
    $sw.Stop()
    Write-Host ("native build: {0:N2}s, {1:N0} bytes" -f $sw.Elapsed.TotalSeconds, (Get-Item "dist\blood_phase0.exe").Length)

    if (-not $SkipProof) {
        $proof = Join-Path $repo "proof\blood-phase0"
        $web = Join-Path $proof "web"
        New-Item -ItemType Directory -Force -Path $web, (Join-Path $web "assets") | Out-Null
        Copy-Item "web\index.html", "web\host.js" $web -Force
        Copy-Item "dist\blood_phase0.wasm" (Join-Path $web "blood_phase0.wasm") -Force
        Copy-Item "assets\*.png" (Join-Path $web "assets") -Force
        Copy-Item "dist\blood_phase0.exe" (Join-Path $proof "blood_phase0.exe") -Force
        Write-Host "proof site assembled: $web"
    }
} finally {
    Pop-Location
}
