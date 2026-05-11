# GS1 Code Offline Resolver Build Script

param(
    [string]$Version = "0.1.0",
    [string]$OutputDir = "./dist",
    [switch]$Clean = $false
)

$ErrorActionPreference = "Stop"

if ($Clean) {
    Write-Host "[Clean] Removing old build artifacts..." -ForegroundColor Yellow
    if (Test-Path $OutputDir) {
        Remove-Item -Recurse -Force $OutputDir
    }
}

if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  GS1 Code Offline Resolver Build" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "  Version: $Version" -ForegroundColor White
Write-Host "  Output: $OutputDir" -ForegroundColor White
Write-Host ""

$ProjectRoot = $PSScriptRoot
if (-not $ProjectRoot) {
    $ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
}

Set-Location $ProjectRoot

Write-Host "[Build] Windows AMD64..." -ForegroundColor Green
$outputAmd64 = Join-Path $OutputDir "gs1-code-offline-resolver-windows-amd64.exe"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -ldflags "-s -w -X main.Version=$Version" -o $outputAmd64 .

if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK: $outputAmd64" -ForegroundColor Green
    $sha256 = (Get-FileHash -Path $outputAmd64 -Algorithm SHA256).Hash.ToLower()
    "$sha256  gs1-code-offline-resolver-windows-amd64.exe" | Out-File -FilePath "$outputAmd64.sha256" -Encoding ASCII
    Write-Host "  SHA256: $sha256" -ForegroundColor Gray
} else {
    Write-Host "  FAIL: Windows AMD64 build failed" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "[Build] Windows ARM64..." -ForegroundColor Green
$outputArm64 = Join-Path $OutputDir "gs1-code-offline-resolver-windows-arm64.exe"
$env:GOOS = "windows"
$env:GOARCH = "arm64"
go build -ldflags "-s -w -X main.Version=$Version" -o $outputArm64 .

if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK: $outputArm64" -ForegroundColor Green
    $sha256 = (Get-FileHash -Path $outputArm64 -Algorithm SHA256).Hash.ToLower()
    "$sha256  gs1-code-offline-resolver-windows-arm64.exe" | Out-File -FilePath "$outputArm64.sha256" -Encoding ASCII
    Write-Host "  SHA256: $sha256" -ForegroundColor Gray
} else {
    Write-Host "  FAIL: Windows ARM64 build failed" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Build Complete" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "  Output: $OutputDir" -ForegroundColor White
Write-Host ""
Write-Host "  Files:" -ForegroundColor White
Get-ChildItem $OutputDir | ForEach-Object {
    $size = "{0:N2} MB" -f ($_.Length / 1MB)
    Write-Host "    $($_.Name) ($size)" -ForegroundColor Gray
}
Write-Host ""
