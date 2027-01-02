#requires -Version 5.1
# Build Blood Phase 1A (self-contained: no Go toolchain required).
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File .\build.ps1
# Optional: -SkipProof to build only dist/, -SkipLint to skip blood lint.
param(
    [switch]$SkipProof,
    [switch]$SkipLint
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
    if (-not $SkipLint) {
        blood lint
        if ($LASTEXITCODE -ne 0) { throw "blood lint failed" }
    }

    New-Item -ItemType Directory -Force -Path "dist" | Out-Null

    Write-Host "== wasm32-unknown-unknown cdylib =="
    $sw = [Diagnostics.Stopwatch]::StartNew()
    blood build blood_phase1.root --target wasm32-unknown-unknown --emit cdylib -o "dist\blood_phase1.wasm"
    if ($LASTEXITCODE -ne 0) { throw "wasm build failed" }
    $sw.Stop()
    Write-Host ("wasm build: {0:N2}s, {1:N0} bytes" -f $sw.Elapsed.TotalSeconds, (Get-Item "dist\blood_phase1.wasm").Length)

    Write-Host "== native windows-x64 harness =="
    $sw = [Diagnostics.Stopwatch]::StartNew()
    blood build blood_phase1.main -o "dist\blood_phase1.exe"
    if ($LASTEXITCODE -ne 0) { throw "native build failed" }
    $sw.Stop()
    Write-Host ("native build: {0:N2}s, {1:N0} bytes" -f $sw.Elapsed.TotalSeconds, (Get-Item "dist\blood_phase1.exe").Length)

    if (-not $SkipProof) {
        $proof = Join-Path $repo "proof\blood-phase1"
        $web = Join-Path $proof "web"
        $audioDir = Join-Path $proof "audio"
        New-Item -ItemType Directory -Force -Path $web, (Join-Path $web "assets"), $audioDir | Out-Null

        Write-Host "== native golden harness (movement 11 + catalog 47) =="
        & "dist\blood_phase1.exe" all "assets" $proof
        if ($LASTEXITCODE -ne 0) { throw "native golden harness failed" }
        Write-Host "== native audio probe (WAV export) =="
        & "dist\blood_phase1.exe" audio $audioDir
        if ($LASTEXITCODE -ne 0) { throw "native audio harness failed" }

        Copy-Item "web\index.html", "web\host.js" $web -Force
        Copy-Item "dist\blood_phase1.wasm" (Join-Path $web "blood_phase1.wasm") -Force
        Copy-Item "assets\ko_atlas_16.png", "assets\ko_atlas_16.json", "assets\ko_atlas_32.png", "assets\ko_atlas_32.json" (Join-Path $web "assets") -Force
        Copy-Item "assets\tavern_movement_cases.json", "assets\catalog_rules_cases.json" $proof -Force
        Copy-Item "PROOF_README.md" (Join-Path $proof "README.md") -Force
        Write-Host "proof site assembled: $web"
        Write-Host "next (headless Chrome proof): node tools\run_browser_probe.mjs ..\proof\blood-phase1 9.2"
    }
} finally {
    Pop-Location
}
