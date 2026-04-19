$ErrorActionPreference = "Stop"

$assetsDir = Join-Path $PSScriptRoot "..\internal\transcribe\assets"
$whisperDir = Join-Path $assetsDir "whisper"

if (Test-Path $whisperDir) { Remove-Item -Recurse -Force $whisperDir }
New-Item -ItemType Directory -Force -Path $whisperDir | Out-Null

$whisperVersion = "v1.8.4"
$whisperURL = "https://github.com/ggml-org/whisper.cpp/releases/download/$whisperVersion/whisper-bin-x64.zip"
$zipPath = Join-Path $env:TEMP "whisper-bin-x64.zip"
$extractDir = Join-Path $env:TEMP "whisper-extract"

Write-Host "Downloading whisper.cpp binary $whisperVersion..."
Invoke-WebRequest -Uri $whisperURL -OutFile $zipPath

if (Test-Path $extractDir) { Remove-Item -Recurse -Force $extractDir }
Expand-Archive -Path $zipPath -DestinationPath $extractDir -Force

$releaseDir = Join-Path $extractDir "Release"
if (-not (Test-Path $releaseDir)) {
    throw "Expected Release/ subdir in extracted archive"
}

$neededFiles = @(
    "whisper-cli.exe",
    "whisper.dll",
    "ggml.dll",
    "ggml-base.dll",
    "ggml-cpu.dll"
)
foreach ($file in $neededFiles) {
    $src = Join-Path $releaseDir $file
    $dst = Join-Path $whisperDir $file
    if (-not (Test-Path $src)) {
        throw "Missing $file in archive"
    }
    Copy-Item $src $dst -Force
}
Write-Host "Whisper binaries copied to $whisperDir"

Remove-Item -Recurse -Force $extractDir
Remove-Item $zipPath

$modelURL = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.bin"
$modelPath = Join-Path $assetsDir "ggml-base.bin"
if (-not (Test-Path $modelPath)) {
    Write-Host "Downloading base multilingual model (~150MB)..."
    Invoke-WebRequest -Uri $modelURL -OutFile $modelPath
}

$size = (Get-Item $modelPath).Length / 1MB
Write-Host ("Model ready ({0:N1} MB)" -f $size)

$oldExe = Join-Path $assetsDir "whisper-cpp.exe"
if (Test-Path $oldExe) { Remove-Item $oldExe }

Write-Host "Setup complete."
