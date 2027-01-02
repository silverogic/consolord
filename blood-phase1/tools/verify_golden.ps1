#requires -Version 5.1
# TEMPORARY golden oracle validation (Phase 1A only; delete after the Go reference
# is removed). The Blood build/test/serve paths do NOT invoke Go; this script only
# runs the repository's Go verifier over Blood-produced results to prove parity.
# Usage: powershell -NoProfile -ExecutionPolicy Bypass -File tools\verify_golden.ps1
$ErrorActionPreference = "Stop"
$proj = $PSScriptRoot | Split-Path -Parent
$repo = Split-Path $proj -Parent
$proof = Join-Path $repo "proof\blood-phase1"
$log = Join-Path $proof "golden_verifier_log.txt"
Push-Location $repo
try {
    $lines = @()
    $lines += "== go run ./docs/BLOOD_PORT_SPECS/golden/verify (movement) =="
    $cmd1 = "go run ./docs/BLOOD_PORT_SPECS/golden/verify -fixture docs/BLOOD_PORT_SPECS/golden/tavern_movement_cases.json -results proof/blood-phase1/blood_movement_results.json"
    $lines += "$ $cmd1"
    $out1 = & go run ./docs/BLOOD_PORT_SPECS/golden/verify -fixture docs/BLOOD_PORT_SPECS/golden/tavern_movement_cases.json -results proof/blood-phase1/blood_movement_results.json 2>&1
    $code1 = $LASTEXITCODE
    $lines += $out1
    $lines += "exit=$code1"
    $lines += ""
    $lines += "== go run ./docs/BLOOD_PORT_SPECS/golden/verify (catalog rules) =="
    $cmd2 = "go run ./docs/BLOOD_PORT_SPECS/golden/verify -fixture docs/BLOOD_PORT_SPECS/golden/catalog_rules_cases.json -results proof/blood-phase1/blood_catalog_results.json"
    $lines += "$ $cmd2"
    $out2 = & go run ./docs/BLOOD_PORT_SPECS/golden/verify -fixture docs/BLOOD_PORT_SPECS/golden/catalog_rules_cases.json -results proof/blood-phase1/blood_catalog_results.json 2>&1
    $code2 = $LASTEXITCODE
    $lines += $out2
    $lines += "exit=$code2"
    $lines | Set-Content -Encoding utf8 $log
    Get-Content $log
    if ($code1 -ne 0 -or $code2 -ne 0) { throw "golden verifier reported failures (movement=$code1 catalog=$code2)" }
} finally {
    Pop-Location
}
