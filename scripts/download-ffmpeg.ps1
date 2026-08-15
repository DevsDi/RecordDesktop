# FFmpeg download script
# Downloads FFmpeg and extracts ffmpeg.exe to build/ffmpeg/
# Tries gyan.dev first, falls back to GitHub BtbN mirror if unavailable
# Usage: .\scripts\download-ffmpeg.ps1 [-Force]
#   -Force: force re-download even if file exists

param(
    [switch]$Force
)

$ErrorActionPreference = "Stop"

# Path configuration
$ProjectRoot = Split-Path -Parent $PSScriptRoot
$BuildDir = Join-Path $ProjectRoot "build\ffmpeg"
$TargetExe = Join-Path $BuildDir "ffmpeg.exe"
$TempZip = Join-Path $ProjectRoot "build\ffmpeg-temp.zip"
$TempExtractDir = Join-Path $ProjectRoot "build\ffmpeg-temp-extract"

# Download sources (primary + fallback)
$DownloadSources = @(
    @{ Name = "gyan.dev";       Url = "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip" },
    @{ Name = "GitHub BtbN";    Url = "https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl.zip" }
)

# Check if already exists
if ((Test-Path $TargetExe) -and (-not $Force)) {
    $fileSize = (Get-Item $TargetExe).Length / 1MB
    Write-Host "[SKIP] ffmpeg.exe already exists ($([math]::Round($fileSize, 1)) MB). Use -Force to re-download." -ForegroundColor Yellow
    exit 0
}

# Create target directory
if (-not (Test-Path $BuildDir)) {
    New-Item -ItemType Directory -Path $BuildDir -Force | Out-Null
    Write-Host "[INFO] Created directory: $BuildDir"
}

# Download FFmpeg from available source
Write-Host "[DOWNLOAD] Downloading FFmpeg..." -ForegroundColor Cyan
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$ProgressPreference = 'SilentlyContinue'
$downloaded = $false

foreach ($source in $DownloadSources) {
    Write-Host "[DOWNLOAD] Trying $($source.Name): $($source.Url)"
    try {
        Invoke-WebRequest -Uri $source.Url -OutFile $TempZip -UseBasicParsing -TimeoutSec 300
        $zipSize = (Get-Item $TempZip).Length / 1MB
        Write-Host "[DONE] Download complete from $($source.Name): $([math]::Round($zipSize, 1)) MB" -ForegroundColor Green
        $downloaded = $true
        break
    }
    catch {
        Write-Host "[WARN] $($source.Name) failed: $($_.Exception.Message)" -ForegroundColor Yellow
        if (Test-Path $TempZip) { Remove-Item $TempZip -Force }
    }
}
$ProgressPreference = 'Continue'

if (-not $downloaded) {
    Write-Host "[ERROR] All download sources failed" -ForegroundColor Red
    Write-Host "[HINT] Download manually from any source above and place ffmpeg.exe in: $BuildDir" -ForegroundColor Yellow
    exit 1
}

# Extract
Write-Host "[EXTRACT] Extracting zip..."
try {
    if (Test-Path $TempExtractDir) {
        Remove-Item $TempExtractDir -Recurse -Force
    }
    Expand-Archive -Path $TempZip -DestinationPath $TempExtractDir -Force
    Write-Host "[DONE] Extraction complete" -ForegroundColor Green
}
catch {
    Write-Host "[ERROR] Extraction failed: $($_.Exception.Message)" -ForegroundColor Red
    if (Test-Path $TempZip) { Remove-Item $TempZip -Force }
    if (Test-Path $TempExtractDir) { Remove-Item $TempExtractDir -Recurse -Force }
    exit 1
}

# Find ffmpeg.exe and copy to target
Write-Host "[EXTRACT] Finding ffmpeg.exe..."
try {
    $foundExe = Get-ChildItem -Path $TempExtractDir -Recurse -Filter "ffmpeg.exe" | Select-Object -First 1

    if (-not $foundExe) {
        throw "ffmpeg.exe not found in extracted archive"
    }

    if (-not (Test-Path $BuildDir)) {
        New-Item -ItemType Directory -Path $BuildDir -Force | Out-Null
    }
    Copy-Item -Path $foundExe.FullName -Destination $TargetExe -Force
    Write-Host "[DONE] Extracted to: $TargetExe" -ForegroundColor Green
}
catch {
    Write-Host "[ERROR] Extract failed: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}
finally {
    Write-Host "[CLEANUP] Removing temp files..."
    if (Test-Path $TempZip) { Remove-Item $TempZip -Force }
    if (Test-Path $TempExtractDir) { Remove-Item $TempExtractDir -Recurse -Force }
}

# Verify
Write-Host ""
Write-Host "[VERIFY] Checking FFmpeg..." -ForegroundColor Cyan
if (Test-Path $TargetExe) {
    $fileSize = (Get-Item $TargetExe).Length / 1MB
    Write-Host "[OK] ffmpeg.exe is ready" -ForegroundColor Green
    Write-Host "[INFO] Path: $TargetExe"
    Write-Host "[INFO] Size: $([math]::Round($fileSize, 1)) MB"
    Write-Host ""

    try {
        $versionOutput = & $TargetExe -version 2>&1 | Select-Object -First 3
        Write-Host "[VERSION]" -ForegroundColor Cyan
        $versionOutput | ForEach-Object { Write-Host "  $_" }
    }
    catch {
        Write-Host "[WARN] Cannot run ffmpeg -version, but file exists" -ForegroundColor Yellow
    }
}
else {
    Write-Host "[ERROR] Verification failed: ffmpeg.exe not found" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "[DONE] FFmpeg installation complete!" -ForegroundColor Green
